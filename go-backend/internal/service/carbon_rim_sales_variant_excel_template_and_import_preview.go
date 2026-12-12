package service

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

const (
	carbonRimSalesVariantTemplateSheetName       = "车圈SKU"
	carbonRimSalesVariantTemplateInstructionsTab = "填写说明"
	carbonRimSalesVariantTemplateListsTab        = "选项列表"
	carbonRimSalesVariantTemplateMaximumRows     = 5000
)

var carbonRimSalesVariantTemplateColumns = []string{
	"SKU",
	"SKU名称",
	"价格",
	"库存",
	"车圈重量(g)",
	"默认SKU",
	"启用",
	"孔数",
	"孔位布局",
	"涂装代码",
	"水标/LOGO名称",
	"重量公差(g)",
	"ERD(mm)",
	"ERD测量约定",
}

var carbonRimSalesVariantTemplateFinishCodePattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type CarbonRimSalesVariantExcelImportRow struct {
	RowNumber            int      `json:"row_number"`
	SKU                  string   `json:"sku"`
	Title                string   `json:"title"`
	Price                string   `json:"price"`
	Stock                int      `json:"stock"`
	WeightGrams          int      `json:"weight_grams"`
	IsDefault            bool     `json:"is_default"`
	IsActive             bool     `json:"is_active"`
	SpokeHoleCount       int      `json:"spoke_hole_count"`
	DrillingPattern      string   `json:"drilling_pattern"`
	FinishCode           string   `json:"finish_code"`
	DecalName            string   `json:"decal_name"`
	WeightToleranceGrams string   `json:"weight_tolerance_grams"`
	ERDMM                string   `json:"erd_mm"`
	ERDMeasurementNotes  string   `json:"erd_measurement_notes"`
	Errors               []string `json:"errors"`
}

type CarbonRimSalesVariantExcelImportPreview struct {
	Rows        []CarbonRimSalesVariantExcelImportRow `json:"rows"`
	Errors      []string                              `json:"errors"`
	MaximumRows int                                   `json:"maximum_rows"`
}

// BuildCarbonRimSalesVariantExcelTemplate creates the dedicated vehicle-rim SKU workbook.
func BuildCarbonRimSalesVariantExcelTemplate() ([]byte, error) {
	file := excelize.NewFile()
	defer func() { _ = file.Close() }()

	defaultSheet := file.GetSheetName(0)
	if err := file.SetSheetName(defaultSheet, carbonRimSalesVariantTemplateSheetName); err != nil {
		return nil, err
	}
	if _, err := file.NewSheet(carbonRimSalesVariantTemplateInstructionsTab); err != nil {
		return nil, err
	}
	if _, err := file.NewSheet(carbonRimSalesVariantTemplateListsTab); err != nil {
		return nil, err
	}
	if err := file.SetSheetVisible(carbonRimSalesVariantTemplateListsTab, false, true); err != nil {
		return nil, err
	}

	headerStyle, err := file.NewStyle(&excelize.Style{
		Font:       &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:       excelize.Fill{Type: "pattern", Color: []string{"1F2937"}, Pattern: 1},
		Alignment:  &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Protection: &excelize.Protection{Locked: true},
	})
	if err != nil {
		return nil, err
	}
	bodyStyle, err := file.NewStyle(&excelize.Style{
		Alignment:  &excelize.Alignment{Vertical: "center", WrapText: true},
		Protection: &excelize.Protection{Locked: false},
	})
	if err != nil {
		return nil, err
	}
	instructionStyle, err := file.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Alignment: &excelize.Alignment{Vertical: "top", WrapText: true},
	})
	if err != nil {
		return nil, err
	}

	for columnIndex, column := range carbonRimSalesVariantTemplateColumns {
		cell, err := excelize.CoordinatesToCellName(columnIndex+1, 1)
		if err != nil {
			return nil, err
		}
		if err := file.SetCellValue(carbonRimSalesVariantTemplateSheetName, cell, column); err != nil {
			return nil, err
		}
	}
	if err := file.SetCellStyle(carbonRimSalesVariantTemplateSheetName, "A1", "N1", headerStyle); err != nil {
		return nil, err
	}
	if err := file.SetCellStyle(carbonRimSalesVariantTemplateSheetName, "A2", "N5001", bodyStyle); err != nil {
		return nil, err
	}
	if err := file.SetRowHeight(carbonRimSalesVariantTemplateSheetName, 1, 32); err != nil {
		return nil, err
	}
	for _, width := range []struct {
		start string
		end   string
		value float64
	}{
		{"A", "A", 22}, {"B", "B", 24}, {"C", "E", 16}, {"F", "G", 14},
		{"H", "J", 20}, {"K", "K", 24}, {"L", "M", 18}, {"N", "N", 42},
	} {
		if err := file.SetColWidth(carbonRimSalesVariantTemplateSheetName, width.start, width.end, width.value); err != nil {
			return nil, err
		}
	}
	if err := file.AutoFilter(carbonRimSalesVariantTemplateSheetName, "A1:N5001", nil); err != nil {
		return nil, err
	}
	if err := file.SetPanes(carbonRimSalesVariantTemplateSheetName, &excelize.Panes{
		Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft",
	}); err != nil {
		return nil, err
	}

	instructions := [][]interface{}{
		{"填写范围", "仅用于车圈商品。每行填写一条真实销售 SKU，不会根据孔数、涂装或水标自动组合。"},
		{"必填字段", "SKU、价格、库存、车圈重量、默认SKU、启用、孔数、孔位布局、涂装代码。"},
		{"允许空值", "SKU名称、水标/LOGO名称、重量公差、ERD 和 ERD测量约定可空。水标名称留空表示无水标。"},
		{"默认SKU", "默认SKU 列每次导入必须且只能有一行填写“是”，其他 SKU 填“否”。"},
		{"是否启用", "默认SKU 和启用列只接受“是”或“否”。库存和重量必须为非负整数。"},
		{"孔位布局", "只接受 uniform、paired、2-to-1、g3。孔数范围为 1 至 128。"},
		{"涂装代码", "使用小写字母、数字和短横线，例如 ud-matte。新代码会加入商品选项目录，之后需关联图片。"},
		{"现有 SKU", "导入时按 SKU 编码更新对应行。已保存 SKU 的孔数不可修改；未列入文件的现有 SKU 保留。"},
		{"其他字段", "价格按商品币种填写。线路计费模板、SKU 图片和成本不在模板中，现有 SKU 更新时保留这些资料。"},
		{"导入流程", "上传后先预览逐行校验结果。应用后只更新当前商品编辑表单，仍需在页面检查并保存商品。"},
		{"填写示例", "R45-24-MATTE｜普通版｜199.00｜12｜430｜是｜是｜24｜uniform｜ud-matte｜黑色水标｜2｜532｜按条帽座测量"},
		{"行数限制", fmt.Sprintf("最多填写 %d 条 SKU，从第 2 行开始填写；不要改动或删除第一行表头。", carbonRimSalesVariantTemplateMaximumRows)},
	}
	for rowIndex, row := range instructions {
		if err := file.SetSheetRow(carbonRimSalesVariantTemplateInstructionsTab, fmt.Sprintf("A%d", rowIndex+1), &row); err != nil {
			return nil, err
		}
	}
	if err := file.SetCellStyle(carbonRimSalesVariantTemplateInstructionsTab, "A1", fmt.Sprintf("B%d", len(instructions)), instructionStyle); err != nil {
		return nil, err
	}
	if err := file.SetColWidth(carbonRimSalesVariantTemplateInstructionsTab, "A", "A", 18); err != nil {
		return nil, err
	}
	if err := file.SetColWidth(carbonRimSalesVariantTemplateInstructionsTab, "B", "B", 108); err != nil {
		return nil, err
	}

	for rowIndex, value := range []string{"uniform", "paired", "2-to-1", "g3"} {
		if err := file.SetCellValue(carbonRimSalesVariantTemplateListsTab, fmt.Sprintf("A%d", rowIndex+1), value); err != nil {
			return nil, err
		}
	}
	for rowIndex, value := range []string{"是", "否"} {
		if err := file.SetCellValue(carbonRimSalesVariantTemplateListsTab, fmt.Sprintf("B%d", rowIndex+1), value); err != nil {
			return nil, err
		}
	}
	for _, validation := range []struct {
		column string
		list   string
		count  int
	}{
		{"F", "B", 2}, {"G", "B", 2}, {"I", "A", 4},
	} {
		dataValidation := excelize.NewDataValidation(true)
		dataValidation.Sqref = fmt.Sprintf("%s2:%s%d", validation.column, validation.column, carbonRimSalesVariantTemplateMaximumRows+1)
		dataValidation.SetSqrefDropList(fmt.Sprintf("'%s'!$%s$1:$%s$%d", carbonRimSalesVariantTemplateListsTab, validation.list, validation.list, validation.count))
		dataValidation.SetError(excelize.DataValidationErrorStyleStop, "请选择列表值", "请使用当前模板提供的下拉值。")
		if err := file.AddDataValidation(carbonRimSalesVariantTemplateSheetName, dataValidation); err != nil {
			return nil, err
		}
	}
	for _, sheetName := range []string{carbonRimSalesVariantTemplateSheetName, carbonRimSalesVariantTemplateInstructionsTab, carbonRimSalesVariantTemplateListsTab} {
		if err := file.ProtectSheet(sheetName, &excelize.SheetProtectionOptions{
			Password: "carbon-rim-template", SelectLockedCells: true, SelectUnlockedCells: true,
			AutoFilter: sheetName == carbonRimSalesVariantTemplateSheetName,
		}); err != nil {
			return nil, err
		}
	}

	var output bytes.Buffer
	if err := file.Write(&output); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

// PreviewCarbonRimSalesVariantExcelImport parses and validates workbook rows without saving product data.
func PreviewCarbonRimSalesVariantExcelImport(reader io.Reader) (CarbonRimSalesVariantExcelImportPreview, error) {
	file, err := excelize.OpenReader(reader)
	if err != nil {
		return CarbonRimSalesVariantExcelImportPreview{}, fmt.Errorf("cannot open Excel workbook: %w", err)
	}
	defer func() { _ = file.Close() }()

	rows, err := file.GetRows(carbonRimSalesVariantTemplateSheetName)
	if err != nil {
		return CarbonRimSalesVariantExcelImportPreview{}, fmt.Errorf("cannot read worksheet %q: %w", carbonRimSalesVariantTemplateSheetName, err)
	}
	if len(rows) == 0 {
		return CarbonRimSalesVariantExcelImportPreview{}, fmt.Errorf("worksheet %q is empty", carbonRimSalesVariantTemplateSheetName)
	}
	if err := validateCarbonRimSalesVariantExcelTemplateHeader(rows[0]); err != nil {
		return CarbonRimSalesVariantExcelImportPreview{}, err
	}
	if len(rows) > carbonRimSalesVariantTemplateMaximumRows+1 {
		return CarbonRimSalesVariantExcelImportPreview{}, fmt.Errorf("Excel file contains more than %d SKU rows", carbonRimSalesVariantTemplateMaximumRows)
	}

	preview := CarbonRimSalesVariantExcelImportPreview{
		Rows:        make([]CarbonRimSalesVariantExcelImportRow, 0, len(rows)-1),
		Errors:      []string{},
		MaximumRows: carbonRimSalesVariantTemplateMaximumRows,
	}
	seenSKUs := make(map[string]int)
	defaultRows := make([]int, 0, 2)
	for rowIndex, cells := range rows[1:] {
		if carbonRimExcelRowIsEmpty(cells) {
			continue
		}
		rowNumber := rowIndex + 2
		if rowNumber > carbonRimSalesVariantTemplateMaximumRows+1 {
			return CarbonRimSalesVariantExcelImportPreview{}, fmt.Errorf("row %d is outside the supported template range", rowNumber)
		}
		row := parseCarbonRimSalesVariantExcelRow(cells, rowNumber)
		if len(cells) > len(carbonRimSalesVariantTemplateColumns) {
			for _, value := range cells[len(carbonRimSalesVariantTemplateColumns):] {
				if strings.TrimSpace(value) != "" {
					row.Errors = append(row.Errors, "模板之外的列包含数据，请检查文件列数")
					break
				}
			}
		}
		key := strings.ToLower(row.SKU)
		if key != "" {
			if previousRow, exists := seenSKUs[key]; exists {
				row.Errors = append(row.Errors, fmt.Sprintf("SKU 与第 %d 行重复", previousRow))
			} else {
				seenSKUs[key] = rowNumber
			}
		}
		if row.IsDefault && !hasCarbonRimExcelCellError(row.Errors, "默认SKU") {
			defaultRows = append(defaultRows, rowNumber)
		}
		preview.Rows = append(preview.Rows, row)
	}
	if len(preview.Rows) == 0 {
		return CarbonRimSalesVariantExcelImportPreview{}, fmt.Errorf("Excel file contains no SKU rows")
	}
	if len(defaultRows) != 1 {
		preview.Errors = append(preview.Errors, "默认SKU 列必须且只能有一行填写“是”")
	}
	return preview, nil
}

func validateCarbonRimSalesVariantExcelTemplateHeader(header []string) error {
	if len(header) != len(carbonRimSalesVariantTemplateColumns) {
		return fmt.Errorf("表头列数不正确，请使用车圈 SKU 模板，不要删除、增加或调换列")
	}
	for index, expected := range carbonRimSalesVariantTemplateColumns {
		if strings.TrimSpace(header[index]) != expected {
			return fmt.Errorf("第 %d 列表头应为“%s”，请使用原始模板", index+1, expected)
		}
	}
	return nil
}

func parseCarbonRimSalesVariantExcelRow(cells []string, rowNumber int) CarbonRimSalesVariantExcelImportRow {
	cell := func(index int) string {
		if index >= len(cells) {
			return ""
		}
		return strings.TrimSpace(cells[index])
	}
	row := CarbonRimSalesVariantExcelImportRow{
		RowNumber:            rowNumber,
		SKU:                  cell(0),
		Title:                cell(1),
		Price:                cell(2),
		DrillingPattern:      cell(8),
		FinishCode:           cell(9),
		DecalName:            cell(10),
		WeightToleranceGrams: cell(11),
		ERDMM:                cell(12),
		ERDMeasurementNotes:  cell(13),
		Errors:               []string{},
	}
	if row.SKU == "" {
		row.addError("SKU", "不能为空")
	} else if utf8.RuneCountInString(row.SKU) > 120 {
		row.addError("SKU", "不能超过 120 个字符")
	}
	if utf8.RuneCountInString(row.Title) > 160 {
		row.addError("SKU名称", "不能超过 160 个字符")
	}
	row.validateNonNegativeDecimal(row.Price, "价格", true)
	row.Stock, _ = row.parseNonNegativeInteger(cell(3), "库存", true)
	row.WeightGrams, _ = row.parseNonNegativeInteger(cell(4), "车圈重量", true)
	row.IsDefault, _ = row.parseCarbonRimExcelBoolean(cell(5), "默认SKU", true)
	row.IsActive, _ = row.parseCarbonRimExcelBoolean(cell(6), "启用", true)
	row.SpokeHoleCount, _ = row.parseNonNegativeInteger(cell(7), "孔数", true)
	if row.SpokeHoleCount < 1 || row.SpokeHoleCount > 128 {
		row.addError("孔数", "必须为 1 到 128 之间的整数")
	}
	if row.DrillingPattern == "" {
		row.addError("孔位布局", "不能为空")
	} else if row.DrillingPattern != "uniform" && row.DrillingPattern != "paired" && row.DrillingPattern != "2-to-1" && row.DrillingPattern != "g3" {
		row.addError("孔位布局", "只接受 uniform、paired、2-to-1 或 g3")
	}
	if row.FinishCode == "" {
		row.addError("涂装代码", "不能为空")
	} else if !carbonRimSalesVariantTemplateFinishCodePattern.MatchString(row.FinishCode) || len(row.FinishCode) > 80 {
		row.addError("涂装代码", "使用小写字母、数字和短横线，最多 80 个字符")
	}
	if len(row.DecalName) > 120 {
		row.addError("水标/LOGO名称", "不能超过 120 字节")
	}
	row.validateNonNegativeDecimal(row.WeightToleranceGrams, "重量公差", false)
	row.validateNonNegativeDecimal(row.ERDMM, "ERD", false)
	if row.ERDMM != "" {
		value, _ := strconv.ParseFloat(row.ERDMM, 64)
		if value <= 0 {
			row.addError("ERD", "填写时必须大于 0")
		}
		if row.ERDMeasurementNotes == "" {
			row.addError("ERD测量约定", "填写 ERD 时必填")
		}
	}
	if len(row.ERDMeasurementNotes) > 1000 {
		row.addError("ERD测量约定", "不能超过 1000 字节")
	}
	return row
}

func (row *CarbonRimSalesVariantExcelImportRow) addError(field, message string) {
	row.Errors = append(row.Errors, field+"："+message)
}

func (row *CarbonRimSalesVariantExcelImportRow) parseNonNegativeInteger(value, field string, required bool) (int, bool) {
	if value == "" {
		if required {
			row.addError(field, "不能为空")
		}
		return 0, false
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		row.addError(field, "必须为非负整数")
		return 0, false
	}
	return parsed, true
}

func (row *CarbonRimSalesVariantExcelImportRow) parseCarbonRimExcelBoolean(value, field string, required bool) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "是", "yes", "true", "1":
		return true, true
	case "否", "no", "false", "0":
		return false, true
	case "":
		if required {
			row.addError(field, "请选择是或否")
		}
	default:
		row.addError(field, "只接受是或否")
	}
	return false, false
}

func (row *CarbonRimSalesVariantExcelImportRow) validateNonNegativeDecimal(value, field string, required bool) {
	if value == "" {
		if required {
			row.addError(field, "不能为空")
		}
		return
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed < 0 {
		row.addError(field, "必须为非负数")
	}
}

func hasCarbonRimExcelCellError(errors []string, field string) bool {
	for _, message := range errors {
		if strings.HasPrefix(message, field+"：") {
			return true
		}
	}
	return false
}

func carbonRimExcelRowIsEmpty(cells []string) bool {
	for _, value := range cells {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}
	return true
}
