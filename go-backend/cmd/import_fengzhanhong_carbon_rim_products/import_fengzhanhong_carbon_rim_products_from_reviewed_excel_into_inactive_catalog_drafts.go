package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	productdomain "commerce-platform/internal/domain/product"

	"github.com/xuri/excelize/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	defaultCarbonRimSourceWorkbookPath = `C:\Users\P16V\Desktop\WIEL\风展红车圈产品截型图目录 -  的副本.xlsx`
	carbonRimSourceWorksheetName       = "车圈产品截型目录表"
	carbonRimProductSourceLocale       = "zh_cn"
	carbonRimProductSourceCurrency     = "USD"
	carbonRimProductSourceCategory     = "carbon-rim"
	carbonRimProductSourceNamePrefix   = "丰展宏"
)

type carbonRimSourceRow struct {
	model                string
	buildVersion         string
	ridingUses           []string
	sourceStructure      string
	wheelSize            string
	beadSeatDiameterMM   float64
	internalWidthMM      float64
	depthMM              float64
	externalWidthMM      float64
	netWeightGrams       float64
	weightToleranceGrams float64
	erdMM                *float64
	maximumPressurePSI   float64
	sourceNote           string
}

type carbonRimProductImportRecord struct {
	slug                     string
	name                     string
	model                    string
	technicalNotes           []string
	specification            *productdomain.CarbonRimSpecification
	variants                 []productdomain.ProductVariant
	sourceRowsByBuildVersion map[string][]carbonRimSourceRow
}

var carbonRimModelPattern = regexp.MustCompile(`^[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*`)

func main() {
	workbookPath := flag.String("source-excel", defaultCarbonRimSourceWorkbookPath, "丰展宏车圈规格来源 Excel")
	databaseURL := flag.String("database-url", os.Getenv("FENGZHANHONG_CARBON_RIM_DATABASE_URL"), "目标 PostgreSQL URL，优先读取 FENGZHANHONG_CARBON_RIM_DATABASE_URL")
	expectedDatabaseName := flag.String("expected-database-name", "", "必须与 PostgreSQL 当前数据库名称一致")
	applyChanges := flag.Bool("apply", false, "写入未上架草稿，默认仅预览")
	refreshExistingDrafts := flag.Bool("refresh-existing-drafts", false, "把来源重量和公差补入已有未上架草稿，并清理已移除的旧规格字段")
	flag.Parse()

	if err := run(*workbookPath, *databaseURL, *expectedDatabaseName, *applyChanges, *refreshExistingDrafts); err != nil {
		log.Fatal(err)
	}
}

func run(workbookPath, databaseURL, expectedDatabaseName string, applyChanges, refreshExistingDrafts bool) error {
	if refreshExistingDrafts && !applyChanges {
		return errors.New("--refresh-existing-drafts 需要同时传入 --apply")
	}
	if strings.TrimSpace(databaseURL) == "" {
		return errors.New("请设置 FENGZHANHONG_CARBON_RIM_DATABASE_URL 或传入 --database-url")
	}
	if strings.TrimSpace(expectedDatabaseName) == "" {
		return errors.New("请传入 --expected-database-name，避免写入错误数据库")
	}

	records, sourceRowCount, err := readFengzhanhongCarbonRimSourceWorkbook(workbookPath)
	if err != nil {
		return err
	}
	database, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		return fmt.Errorf("连接目标 PostgreSQL 失败: %w", err)
	}
	sqlDatabase, err := database.DB()
	if err != nil {
		return fmt.Errorf("读取 PostgreSQL 连接失败: %w", err)
	}
	defer sqlDatabase.Close()

	var currentDatabaseName string
	if err := database.Raw("SELECT current_database()").Scan(&currentDatabaseName).Error; err != nil {
		return fmt.Errorf("无法确认目标数据库名称: %w", err)
	}
	if currentDatabaseName != expectedDatabaseName {
		return fmt.Errorf("目标数据库为 %q，与 --expected-database-name=%q 不一致", currentDatabaseName, expectedDatabaseName)
	}
	if err := requireRidingUseCatalogMigration(database); err != nil {
		return err
	}

	var category struct {
		ID uint
	}
	if err := database.Table("product_categories").Select("id").Where("slug = ? AND is_enabled = TRUE", carbonRimProductSourceCategory).Take(&category).Error; err != nil {
		return fmt.Errorf("无法读取已启用的碳纤维车圈系统分类: %w", err)
	}
	for index := range records {
		records[index].specification.SchemaVersion = 1
	}
	if err := validateCarbonRimImportRecords(records); err != nil {
		return err
	}

	existingProductCount, existingVariantCount, err := validateCarbonRimImportConflicts(database, records)
	if err != nil {
		return err
	}
	variantCount := countCarbonRimImportVariants(records)
	fmt.Printf("来源工作表 %s：%d 条明细，%d 个型号，%d 个销售 SKU。\n", carbonRimSourceWorksheetName, sourceRowCount, len(records), variantCount)
	if refreshExistingDrafts {
		fmt.Printf("目标数据库 %s，分类 ID %d。将刷新 %d 个已有未上架型号和 %d 个 SKU 的来源重量字段。\n", currentDatabaseName, category.ID, existingProductCount, existingVariantCount)
	} else {
		fmt.Printf("目标数据库 %s，分类 ID %d。%d 个型号已完整存在，%d 个已有 SKU 将保留。\n", currentDatabaseName, category.ID, existingProductCount, existingVariantCount)
	}
	fmt.Println("新增草稿的商品状态为 inactive，SKU 库存和价格为 0。")
	for _, record := range records {
		for _, variant := range record.variants {
			if variant.Weight == 0 {
				fmt.Printf("SKU %s：重量待人工核实\n", variant.SKU)
				continue
			}
			fmt.Printf("SKU %s：%d g\n", variant.SKU, variant.Weight)
		}
	}
	if !applyChanges {
		fmt.Println("当前为预览模式。传入 --apply 后才会写入 PostgreSQL。")
		return nil
	}

	var createdSlugs []string
	var refreshedSlugs []string
	if err := database.Transaction(func(transaction *gorm.DB) error {
		if _, _, err := validateCarbonRimImportConflicts(transaction, records); err != nil {
			return err
		}
		for _, record := range records {
			var existing productdomain.Product
			err := transaction.Where("slug = ? AND locale = ?", record.slug, carbonRimProductSourceLocale).Take(&existing).Error
			if err == nil {
				if refreshExistingDrafts {
					if err := refreshExistingCarbonRimDraftSourceFacts(transaction, existing.ID, record); err != nil {
						return fmt.Errorf("更新已有草稿 %s 的来源规格失败: %w", record.model, err)
					}
					refreshedSlugs = append(refreshedSlugs, record.slug)
				}
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf("检查商品 %s 失败: %w", record.model, err)
			}
			createdProduct := productdomain.Product{
				ProductType:                   productdomain.ProductTypeCarbonRim,
				CarbonRimSpecification:        record.specification,
				ProductCategoryID:             &category.ID,
				MerchantProductIdentifier:     "",
				ManufacturerProductIdentifier: "",
				StandardProductIdentifier:     "",
				Name:                          record.name,
				Slug:                          record.slug,
				Currency:                      carbonRimProductSourceCurrency,
				FulfillmentMode:               productdomain.FulfillmentModeStock,
				Status:                        "inactive",
				Locale:                        carbonRimProductSourceLocale,
				Description:                   "",
				ShortDesc:                     "",
			}
			if err := transaction.Create(&createdProduct).Error; err != nil {
				return fmt.Errorf("写入商品草稿 %s 失败: %w", record.model, err)
			}
			createdSlugs = append(createdSlugs, record.slug)
			for _, sourceVariant := range record.variants {
				variant := sourceVariant
				variant.ProductID = createdProduct.ID
				if err := transaction.Create(&variant).Error; err != nil {
					return fmt.Errorf("写入商品 %s 的 SKU %s 失败: %w", record.model, variant.SKU, err)
				}
			}
		}
		verifiedSlugs := append(createdSlugs, refreshedSlugs...)
		return verifyImportedCarbonRimDrafts(transaction, records, verifiedSlugs)
	}); err != nil {
		return err
	}

	fmt.Printf("已导入或保留 %d 个未上架车圈商品草稿和 %d 个 SKU，补入 %d 个已有草稿。\n", len(records), variantCount, len(refreshedSlugs))
	return nil
}

func refreshExistingCarbonRimDraftSourceFacts(database *gorm.DB, productID uint, sourceRecord carbonRimProductImportRecord) error {
	var existingProduct productdomain.Product
	if err := database.Select("id", "status", "carbon_rim_specification").First(&existingProduct, productID).Error; err != nil {
		return err
	}
	if existingProduct.Status != "inactive" {
		return fmt.Errorf("商品当前状态为 %q，更新只适用于未上架草稿", existingProduct.Status)
	}
	if existingProduct.CarbonRimSpecification == nil {
		return errors.New("草稿缺少碳纤维车圈商品规格")
	}
	technicalNotes := strings.Split(existingProduct.CarbonRimSpecification.TechnicalNotes, "\n")
	for _, note := range sourceRecord.technicalNotes {
		technicalNotes = appendUniqueString(technicalNotes, note)
	}
	existingProduct.CarbonRimSpecification.TechnicalNotes = strings.Join(technicalNotes, "\n")
	if err := database.Model(&productdomain.Product{}).Where("id = ?", productID).
		Update("carbon_rim_specification", existingProduct.CarbonRimSpecification).Error; err != nil {
		return fmt.Errorf("保存商品技术说明并清理旧骑行场景重量字段: %w", err)
	}

	var existingVariants []productdomain.ProductVariant
	if err := database.Where("product_id = ?", productID).Find(&existingVariants).Error; err != nil {
		return fmt.Errorf("读取已有 SKU 失败: %w", err)
	}
	existingBySKU := make(map[string]*productdomain.ProductVariant, len(existingVariants))
	for index := range existingVariants {
		existingBySKU[strings.ToLower(existingVariants[index].SKU)] = &existingVariants[index]
	}
	for _, sourceVariant := range sourceRecord.variants {
		existingVariant := existingBySKU[strings.ToLower(sourceVariant.SKU)]
		if existingVariant == nil {
			return fmt.Errorf("缺少来源 SKU %s", sourceVariant.SKU)
		}
		if existingVariant.Weight == 0 {
			existingVariant.Weight = sourceVariant.Weight
		}
		if existingVariant.CarbonRimSpecification == nil {
			existingVariant.CarbonRimSpecification = &productdomain.CarbonRimVariantSpecification{}
		}
		if existingVariant.CarbonRimSpecification.WeightToleranceGrams == 0 {
			existingVariant.CarbonRimSpecification.WeightToleranceGrams = sourceVariant.CarbonRimSpecification.WeightToleranceGrams
		}
		if err := database.Model(&productdomain.ProductVariant{}).Where("id = ?", existingVariant.ID).Updates(map[string]any{
			"weight_grams":             existingVariant.Weight,
			"carbon_rim_specification": existingVariant.CarbonRimSpecification,
		}).Error; err != nil {
			return fmt.Errorf("保存 SKU %s 重量并清理旧版本/净重字段: %w", sourceVariant.SKU, err)
		}
	}
	return nil
}

func readFengzhanhongCarbonRimSourceWorkbook(workbookPath string) ([]carbonRimProductImportRecord, int, error) {
	workbook, err := excelize.OpenFile(workbookPath)
	if err != nil {
		return nil, 0, fmt.Errorf("打开来源 Excel 失败: %w", err)
	}
	defer workbook.Close()
	rows, err := workbook.GetRows(carbonRimSourceWorksheetName, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, 0, fmt.Errorf("读取来源工作表失败: %w", err)
	}
	if len(rows) < 3 {
		return nil, 0, errors.New("来源工作表没有可导入的规格明细")
	}
	columnByName := make(map[string]int, len(rows[1]))
	for index, name := range rows[1] {
		columnByName[strings.TrimSpace(name)] = index
	}
	requiredColumns := []string{"产品型号", "产品版本", "适配骑行场景", "结构", "轮径", "截面外形(mm)内宽", "截面外形(mm)框高", "截面外形(mm)外宽", "产品重量(g)", "公差范围值(g)", "ERD值(mm)", "最大胎压"}
	for _, name := range requiredColumns {
		if _, exists := columnByName[name]; !exists {
			return nil, 0, fmt.Errorf("来源工作表缺少列 %q", name)
		}
	}

	productsByModel := make(map[string]*carbonRimProductImportRecord)
	for rowIndex := 2; rowIndex < len(rows); rowIndex++ {
		row := rows[rowIndex]
		model := normalizeCarbonRimSourceModel(sourceCellValue(row, columnByName, "产品型号"))
		if model == "" {
			continue
		}
		sourceRow, err := parseCarbonRimSourceRow(row, columnByName, model)
		if err != nil {
			return nil, 0, fmt.Errorf("来源工作表第 %d 行：%w", rowIndex+1, err)
		}
		record := productsByModel[model]
		if record == nil {
			record = &carbonRimProductImportRecord{
				slug:           "fengzhanhong-carbon-rim-" + strings.ToLower(model),
				name:           carbonRimProductSourceNamePrefix + " " + model + " 碳纤维车圈",
				model:          model,
				technicalNotes: []string{"来源：丰展宏《车圈产品截型图目录表》。", "来源表未提供偏心量、气嘴孔尺寸或胎垫要求，待人工核实。"},
				specification: &productdomain.CarbonRimSpecification{
					SchemaVersion:      1,
					Model:              model,
					WheelSize:          sourceRow.wheelSize,
					Material:           "carbon_fiber",
					BeadSeatDiameterMM: sourceRow.beadSeatDiameterMM,
					DepthMM:            sourceRow.depthMM,
					InternalWidthMM:    sourceRow.internalWidthMM,
					ExternalWidthMM:    sourceRow.externalWidthMM,
					MaxTirePressurePSI: floatPointer(sourceRow.maximumPressurePSI),
				},
				sourceRowsByBuildVersion: make(map[string][]carbonRimSourceRow),
			}
			if model == "T003" {
				record.technicalNotes = appendUniqueString(record.technicalNotes, "来源型号栏注明封闭轮，ERD 标记为无，框高未填写。")
			}
			productsByModel[model] = record
		} else if err := ensureSourceRowsShareCarbonRimProductFacts(record.specification, sourceRow); err != nil {
			return nil, 0, fmt.Errorf("型号 %s 的来源明细存在不一致：%w", model, err)
		}
		for _, ridingUse := range sourceRow.ridingUses {
			if !containsString(record.specification.RidingUses, ridingUse) {
				record.specification.RidingUses = append(record.specification.RidingUses, ridingUse)
			}
		}
		record.sourceRowsByBuildVersion[sourceRow.buildVersion] = append(record.sourceRowsByBuildVersion[sourceRow.buildVersion], sourceRow)
		if len(sourceRow.ridingUses) == 0 {
			return nil, 0, fmt.Errorf("型号 %s 的来源骑行场景为空，无法按车圈轮径推定适用场景", model)
		}
		if sourceRow.sourceStructure == "Hookless" {
			record.specification.BeadStructure = "hookless"
			record.technicalNotes = appendUniqueString(record.technicalNotes, "来源表结构栏为 Hookless，未单独说明真空胎兼容性。")
		} else if sourceRow.sourceStructure != "" {
			record.technicalNotes = appendUniqueString(record.technicalNotes, "来源表结构栏原文为 "+sourceRow.sourceStructure+"，胎圈结构与真空胎兼容性待确认。")
		}
		if sourceRow.erdMM != nil {
			record.technicalNotes = appendUniqueString(record.technicalNotes, "ERD 来自来源表，测量口径未注明，需人工核对。")
		}
		if sourceRow.sourceNote != "" {
			record.technicalNotes = appendUniqueString(record.technicalNotes, "来源备注："+sourceRow.sourceNote)
		}

		variantByVersion := findCarbonRimImportVariant(record.variants, model, sourceRow.buildVersion)
		if variantByVersion == nil {
			variant := buildCarbonRimImportVariant(model, sourceRow.buildVersion)
			variant.SortOrder = len(record.variants) * 10
			record.variants = append(record.variants, variant)
			variantByVersion = &record.variants[len(record.variants)-1]
		}
		if sourceRow.erdMM != nil {
			variantByVersion.CarbonRimSpecification.ERDMM = sourceRow.erdMM
			variantByVersion.CarbonRimSpecification.ERDMeasurementNotes = "来源表 ERD 值，测量口径未说明，待核对。"
		}
	}

	modelNames := make([]string, 0, len(productsByModel))
	for model := range productsByModel {
		modelNames = append(modelNames, model)
	}
	sort.Strings(modelNames)
	products := make([]carbonRimProductImportRecord, 0, len(modelNames))
	for _, model := range modelNames {
		record := productsByModel[model]
		for buildVersion, sourceRows := range record.sourceRowsByBuildVersion {
			variant := findCarbonRimImportVariant(record.variants, model, buildVersion)
			if variant == nil || variant.CarbonRimSpecification == nil {
				return nil, 0, fmt.Errorf("型号 %s 的版本 %s 没有对应销售 SKU", model, buildVersion)
			}
			if err := applyCarbonRimSourceWeightsToSKU(record, variant, sourceRows); err != nil {
				return nil, 0, err
			}
		}
		sort.Slice(record.specification.RidingUses, func(left, right int) bool {
			return carbonRimRidingUseSortOrder(record.specification.RidingUses[left]) < carbonRimRidingUseSortOrder(record.specification.RidingUses[right])
		})
		record.specification.TechnicalNotes = strings.Join(record.technicalNotes, "\n")
		sort.Slice(record.variants, func(left, right int) bool { return record.variants[left].SortOrder < record.variants[right].SortOrder })
		products = append(products, *record)
	}
	return products, len(rows) - 2, nil
}

func applyCarbonRimSourceWeightsToSKU(
	record *carbonRimProductImportRecord,
	variant *productdomain.ProductVariant,
	sourceRows []carbonRimSourceRow,
) error {
	if record == nil || variant == nil || variant.CarbonRimSpecification == nil || len(sourceRows) == 0 {
		return errors.New("车圈 SKU 缺少来源重量明细")
	}
	weightValues := make(map[float64]struct{}, len(sourceRows))
	toleranceValues := make(map[float64]struct{}, len(sourceRows))
	sourceDescriptions := make([]string, 0, len(sourceRows))
	for _, row := range sourceRows {
		weightValues[row.netWeightGrams] = struct{}{}
		toleranceValues[row.weightToleranceGrams] = struct{}{}
		scenes := make([]string, 0, len(row.ridingUses))
		for _, ridingUse := range row.ridingUses {
			scenes = append(scenes, carbonRimRidingUseChineseLabel(ridingUse))
		}
		sourceDescriptions = appendUniqueString(sourceDescriptions, fmt.Sprintf(
			"%s %s±%sg",
			strings.Join(scenes, "/"),
			strconv.FormatFloat(row.netWeightGrams, 'f', -1, 64),
			strconv.FormatFloat(row.weightToleranceGrams, 'f', -1, 64),
		))
	}
	if len(weightValues) == 1 {
		for weight := range weightValues {
			if math.Trunc(weight) != weight {
				return fmt.Errorf("型号 %s 的 SKU %s 来源重量 %sg 不能精确写入整数克字段", record.model, variant.SKU, strconv.FormatFloat(weight, 'f', -1, 64))
			}
			variant.Weight = int(weight)
		}
	}
	if len(toleranceValues) == 1 {
		for tolerance := range toleranceValues {
			variant.CarbonRimSpecification.WeightToleranceGrams = tolerance
		}
	}
	if len(weightValues) > 1 || len(toleranceValues) > 1 {
		sort.Strings(sourceDescriptions)
		versionLabel := variant.Title
		record.technicalNotes = appendUniqueString(record.technicalNotes, fmt.Sprintf(
			"来源表的%s SKU 按骑行场景记录了不同重量（%s）；该 SKU 的统一重量待人工确认。",
			versionLabel,
			strings.Join(sourceDescriptions, "；"),
		))
	}
	return nil
}

func carbonRimRidingUseChineseLabel(code string) string {
	labels := map[string]string{
		"cyclocross":    "CX",
		"gravel":        "Gravel",
		"cross-country": "XC",
		"all-mountain":  "AM",
		"enduro":        "Enduro",
		"track":         "场地骑行",
		"folding-bike":  "折叠车骑行",
	}
	if label, exists := labels[code]; exists {
		return label
	}
	return code
}

func parseCarbonRimSourceRow(row []string, columnByName map[string]int, model string) (carbonRimSourceRow, error) {
	buildVersion, err := normalizeCarbonRimBuildVersion(sourceCellValue(row, columnByName, "产品版本"))
	if err != nil {
		return carbonRimSourceRow{}, err
	}
	wheelSize, beadSeatDiameterMM, err := normalizeCarbonRimWheelSize(sourceCellValue(row, columnByName, "轮径"), model)
	if err != nil {
		return carbonRimSourceRow{}, err
	}
	internalWidthMM, err := parseRequiredCarbonRimSourceNumber(sourceCellValue(row, columnByName, "截面外形(mm)内宽"))
	if err != nil {
		return carbonRimSourceRow{}, fmt.Errorf("内宽：%w", err)
	}
	depthMM, err := parseOptionalCarbonRimSourceNumber(sourceCellValue(row, columnByName, "截面外形(mm)框高"))
	if err != nil {
		return carbonRimSourceRow{}, fmt.Errorf("框高：%w", err)
	}
	externalWidthMM, err := parseRequiredCarbonRimSourceNumber(sourceCellValue(row, columnByName, "截面外形(mm)外宽"))
	if err != nil {
		return carbonRimSourceRow{}, fmt.Errorf("外宽：%w", err)
	}
	netWeightGrams, err := parseRequiredCarbonRimSourceNumber(sourceCellValue(row, columnByName, "产品重量(g)"))
	if err != nil {
		return carbonRimSourceRow{}, fmt.Errorf("净重：%w", err)
	}
	weightToleranceGrams, err := parseWeightTolerance(sourceCellValue(row, columnByName, "公差范围值(g)"))
	if err != nil {
		return carbonRimSourceRow{}, fmt.Errorf("重量公差：%w", err)
	}
	erdMM, err := parseOptionalCarbonRimSourcePointer(sourceCellValue(row, columnByName, "ERD值(mm)"))
	if err != nil {
		return carbonRimSourceRow{}, fmt.Errorf("ERD：%w", err)
	}
	maximumPressurePSI, err := parseMaximumTirePressure(sourceCellValue(row, columnByName, "最大胎压"))
	if err != nil {
		return carbonRimSourceRow{}, fmt.Errorf("最大胎压：%w", err)
	}
	ridingUses, sourceNote, err := normalizeCarbonRimSourceRidingUses(sourceCellValue(row, columnByName, "适配骑行场景"), sourceCellValue(row, columnByName, "备　　注"), model)
	if err != nil {
		return carbonRimSourceRow{}, err
	}
	return carbonRimSourceRow{
		model: model, buildVersion: buildVersion, ridingUses: ridingUses,
		sourceStructure:      strings.TrimSpace(sourceCellValue(row, columnByName, "结构")),
		wheelSize:            wheelSize,
		beadSeatDiameterMM:   beadSeatDiameterMM,
		internalWidthMM:      internalWidthMM,
		depthMM:              depthMM,
		externalWidthMM:      externalWidthMM,
		netWeightGrams:       netWeightGrams,
		weightToleranceGrams: weightToleranceGrams,
		erdMM:                erdMM,
		maximumPressurePSI:   maximumPressurePSI,
		sourceNote:           sourceNote,
	}, nil
}

func normalizeCarbonRimSourceModel(raw string) string {
	match := carbonRimModelPattern.FindString(strings.TrimSpace(raw))
	return match
}

func normalizeCarbonRimBuildVersion(raw string) (string, error) {
	switch strings.TrimSpace(raw) {
	case "普通版":
		return "standard", nil
	case "轻量版":
		return "lightweight", nil
	default:
		return "", fmt.Errorf("不支持的车圈版本 %q", strings.TrimSpace(raw))
	}
}

func normalizeCarbonRimWheelSize(raw, model string) (string, float64, error) {
	value := strings.ToUpper(strings.TrimSpace(raw))
	if value == "" && model == "R5028-20" {
		return "20-inch-451", 451, nil
	}
	switch value {
	case "700C":
		return "700c", 622, nil
	case "29ER":
		return "29-inch", 622, nil
	case "27.5ER":
		return "27.5-inch", 584, nil
	default:
		return "", 0, fmt.Errorf("型号 %s 的轮径 %q 无法映射至商品轮径目录", model, strings.TrimSpace(raw))
	}
}

func normalizeCarbonRimSourceRidingUses(rawScene, rawNote, model string) ([]string, string, error) {
	var uses []string
	for _, scene := range strings.FieldsFunc(strings.ToUpper(strings.TrimSpace(rawScene)), func(character rune) bool {
		return character == '/' || character == ' ' || character == '\n' || character == '\r'
	}) {
		var code string
		switch strings.TrimSpace(scene) {
		case "CX":
			code = "cyclocross"
		case "GRAVEL":
			code = "gravel"
		case "XC":
			code = "cross-country"
		case "AM":
			code = "all-mountain"
		case "ENDURO", "ED":
			code = "enduro"
		case "场地":
			code = "track"
		case "":
		default:
			return nil, "", fmt.Errorf("型号 %s 的骑行场景 %q 尚未映射到内置目录", model, scene)
		}
		if code != "" && !containsString(uses, code) {
			uses = append(uses, code)
		}
	}
	if len(uses) == 0 && model == "R5028-20" {
		uses = append(uses, "folding-bike")
		rawNote = strings.TrimSpace(rawNote + "；来源表未列骑行场景，折叠车场景按用户的 451 分类指示录入")
	}
	return uses, strings.TrimSpace(rawNote), nil
}

func parseRequiredCarbonRimSourceNumber(raw string) (float64, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return 0, errors.New("来源值为空")
	}
	number, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || number <= 0 {
		return 0, fmt.Errorf("来源值 %q 不是正数", raw)
	}
	return number, nil
}

func parseOptionalCarbonRimSourceNumber(raw string) (float64, error) {
	value := strings.TrimSpace(raw)
	if value == "" || value == "无" {
		return 0, nil
	}
	return parseRequiredCarbonRimSourceNumber(value)
}

func parseOptionalCarbonRimSourcePointer(raw string) (*float64, error) {
	number, err := parseOptionalCarbonRimSourceNumber(raw)
	if err != nil || number == 0 {
		return nil, err
	}
	return &number, nil
}

func parseWeightTolerance(raw string) (float64, error) {
	value := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "±"))
	return parseRequiredCarbonRimSourceNumber(value)
}

func parseMaximumTirePressure(raw string) (float64, error) {
	value := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "psi"))
	return parseRequiredCarbonRimSourceNumber(value)
}

func sourceCellValue(row []string, columnByName map[string]int, column string) string {
	index, exists := columnByName[column]
	if !exists || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}

func ensureSourceRowsShareCarbonRimProductFacts(specification *productdomain.CarbonRimSpecification, row carbonRimSourceRow) error {
	if specification.WheelSize != row.wheelSize || specification.BeadSeatDiameterMM != row.beadSeatDiameterMM || specification.InternalWidthMM != row.internalWidthMM || specification.DepthMM != row.depthMM || specification.ExternalWidthMM != row.externalWidthMM || specification.MaxTirePressurePSI == nil || *specification.MaxTirePressurePSI != row.maximumPressurePSI {
		return errors.New("轮径、截面尺寸或最大胎压在不同来源行不一致")
	}
	return nil
}

func buildCarbonRimImportVariant(model, buildVersion string) productdomain.ProductVariant {
	versionLabel := "普通版"
	if buildVersion == "lightweight" {
		versionLabel = "轻量版"
	}
	variantSpecification := &productdomain.CarbonRimVariantSpecification{}
	return productdomain.ProductVariant{
		SKU:                    "FZH-RIM-" + strings.ToUpper(model) + "-" + strings.ToUpper(buildVersion),
		Title:                  versionLabel,
		OptionValues:           "{}",
		Currency:               carbonRimProductSourceCurrency,
		PriceMinor:             0,
		Stock:                  0,
		Weight:                 0,
		CarbonRimSpecification: variantSpecification,
		IsDefault:              buildVersion == "standard",
		IsActive:               true,
		SortOrder:              0,
	}
}

func findCarbonRimImportVariant(variants []productdomain.ProductVariant, model, buildVersion string) *productdomain.ProductVariant {
	expectedSKU := "FZH-RIM-" + strings.ToUpper(model) + "-" + strings.ToUpper(buildVersion)
	for index := range variants {
		if strings.EqualFold(variants[index].SKU, expectedSKU) {
			return &variants[index]
		}
	}
	return nil
}

func validateCarbonRimImportRecords(records []carbonRimProductImportRecord) error {
	if len(records) != 13 {
		return fmt.Errorf("来源 Excel 应归并成 13 个型号，实际得到 %d 个", len(records))
	}
	seenSlugs := make(map[string]struct{}, len(records))
	seenSKUs := make(map[string]struct{})
	for _, record := range records {
		if record.specification == nil || record.specification.Model != record.model || len(record.variants) == 0 {
			return fmt.Errorf("型号 %s 的商品或 SKU 规格不完整", record.model)
		}
		if _, exists := seenSlugs[record.slug]; exists {
			return fmt.Errorf("导入计划中商品 slug 重复：%s", record.slug)
		}
		seenSlugs[record.slug] = struct{}{}
		if err := productdomain.ValidateCarbonRimDraftSpecification(record.specification); err != nil {
			return fmt.Errorf("型号 %s 的草稿规格无效：%w", record.model, err)
		}
		for _, variant := range record.variants {
			if err := productdomain.ValidateCarbonRimDraftVariantSpecification(variant.CarbonRimSpecification); err != nil {
				return fmt.Errorf("型号 %s SKU %s 的草稿规格无效：%w", record.model, variant.SKU, err)
			}
			if _, exists := seenSKUs[strings.ToLower(variant.SKU)]; exists {
				return fmt.Errorf("导入计划中 SKU 重复：%s", variant.SKU)
			}
			seenSKUs[strings.ToLower(variant.SKU)] = struct{}{}
		}
	}
	return nil
}

func validateCarbonRimImportConflicts(database *gorm.DB, records []carbonRimProductImportRecord) (int, int, error) {
	existingProductCount := 0
	existingVariantCount := 0
	for _, record := range records {
		var existing productdomain.Product
		err := database.Where("slug = ? AND locale = ?", record.slug, carbonRimProductSourceLocale).Take(&existing).Error
		if err == nil {
			if existing.ProductType != productdomain.ProductTypeCarbonRim || existing.CarbonRimSpecification == nil || existing.CarbonRimSpecification.Model != record.model {
				return 0, 0, fmt.Errorf("商品 slug %s 已被其他商品使用", record.slug)
			}
			var existingVariants []productdomain.ProductVariant
			if err := database.Where("product_id = ?", existing.ID).Find(&existingVariants).Error; err != nil {
				return 0, 0, fmt.Errorf("检查型号 %s 的 SKU 失败：%w", record.model, err)
			}
			existingSKUs := make(map[string]struct{}, len(existingVariants))
			for _, variant := range existingVariants {
				existingSKUs[strings.ToLower(variant.SKU)] = struct{}{}
			}
			for _, variant := range record.variants {
				if _, exists := existingSKUs[strings.ToLower(variant.SKU)]; !exists {
					return 0, 0, fmt.Errorf("型号 %s 已存在但 SKU %s 不完整，请先人工核对该商品", record.model, variant.SKU)
				}
			}
			existingProductCount++
			existingVariantCount += len(record.variants)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, 0, fmt.Errorf("检查商品 slug %s 失败：%w", record.slug, err)
		}
		for _, variant := range record.variants {
			var conflictingVariant productdomain.ProductVariant
			err := database.Where("sku = ?", variant.SKU).Take(&conflictingVariant).Error
			if err == nil {
				return 0, 0, fmt.Errorf("SKU %s 已被商品 ID %d 使用", variant.SKU, conflictingVariant.ProductID)
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return 0, 0, fmt.Errorf("检查 SKU %s 失败：%w", variant.SKU, err)
			}
		}
	}
	return existingProductCount, existingVariantCount, nil
}

func requireRidingUseCatalogMigration(database *gorm.DB) error {
	var migration struct {
		Version int64
		Dirty   bool
	}
	if err := database.Table("schema_migrations").Take(&migration).Error; err != nil {
		return fmt.Errorf("读取数据库迁移版本失败：%w", err)
	}
	if migration.Dirty || migration.Version < 484 {
		return fmt.Errorf("导入需要已完成迁移 484 或更高版本，当前为 %d（dirty=%t）", migration.Version, migration.Dirty)
	}
	return nil
}

func verifyImportedCarbonRimDrafts(database *gorm.DB, records []carbonRimProductImportRecord, createdSlugs []string) error {
	createdSlugSet := make(map[string]struct{}, len(createdSlugs))
	for _, slug := range createdSlugs {
		createdSlugSet[slug] = struct{}{}
	}
	for _, record := range records {
		if _, created := createdSlugSet[record.slug]; !created {
			continue
		}
		var saved productdomain.Product
		if err := database.Where("slug = ? AND locale = ?", record.slug, carbonRimProductSourceLocale).Preload("Variants").Take(&saved).Error; err != nil {
			return fmt.Errorf("回读型号 %s 失败：%w", record.model, err)
		}
		if saved.Status != "inactive" || saved.ProductType != productdomain.ProductTypeCarbonRim || saved.CarbonRimSpecification == nil || saved.CarbonRimSpecification.Model != record.model {
			return fmt.Errorf("型号 %s 的数据库回读状态或规格不匹配", record.model)
		}
		if len(saved.Variants) != len(record.variants) {
			return fmt.Errorf("型号 %s 的 SKU 数量回读不匹配", record.model)
		}
		for _, variant := range saved.Variants {
			if variant.Stock != 0 || variant.PriceMinor != 0 {
				return fmt.Errorf("型号 %s 的 SKU %s 库存或价格未保持为 0", record.model, variant.SKU)
			}
		}
		var retiredProductFields int64
		if err := database.Raw("SELECT COUNT(*) FROM products WHERE id = ? AND jsonb_exists(carbon_rim_specification, 'riding_use_weight_references')", saved.ID).Scan(&retiredProductFields).Error; err != nil {
			return fmt.Errorf("检查型号 %s 的旧商品重量字段失败: %w", record.model, err)
		}
		if retiredProductFields != 0 {
			return fmt.Errorf("型号 %s 仍包含已移除的场景重量参考字段", record.model)
		}
		var retiredVariantFields int64
		if err := database.Raw("SELECT COUNT(*) FROM product_variants WHERE product_id = ? AND (jsonb_exists(carbon_rim_specification, 'build_version') OR jsonb_exists(carbon_rim_specification, 'net_weight_grams'))", saved.ID).Scan(&retiredVariantFields).Error; err != nil {
			return fmt.Errorf("检查型号 %s 的旧 SKU 重量字段失败: %w", record.model, err)
		}
		if retiredVariantFields != 0 {
			return fmt.Errorf("型号 %s 仍包含已移除的 SKU 版本或净重字段", record.model)
		}
	}
	return nil
}

func carbonRimRidingUseSortOrder(code string) int {
	orders := map[string]int{"road": 10, "gravel": 20, "cyclocross": 30, "cross-country": 40, "trail": 50, "all-mountain": 60, "enduro": 70, "downhill": 80, "triathlon-time-trial": 90, "track": 100, "touring-bikepacking": 110, "urban-commuting": 120, "folding-bike": 130, "snow": 140, "fat-bike": 150, "bmx": 160, "dirt-jump": 170, "trials": 180}
	return orders[code]
}

func floatPointer(value float64) *float64 {
	return &value
}

func containsString(values []string, candidate string) bool {
	for _, value := range values {
		if value == candidate {
			return true
		}
	}
	return false
}

func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func countCarbonRimImportVariants(records []carbonRimProductImportRecord) int {
	count := 0
	for _, record := range records {
		count += len(record.variants)
	}
	return count
}
