package main

import (
	"commerce-platform/internal/domain/axleinterfacecatalog"
	"commerce-platform/internal/service"
)

const verifiedCommonBicycleAxleCatalogVersion = "2026-12-02"

type verifiedCommonBicycleAxleInterfaceStandardSeed struct {
	Standard service.BicycleAxleInterfaceStandardInput
	Sources  []service.BicycleAxleInterfaceSourceInput
	Evidence string
}

func verifiedCommonBicycleAxleInterfaceStandardSourceCatalog() []verifiedCommonBicycleAxleInterfaceStandardSeed {
	createManufacturerProductPageSourceEvidence := func(publisher, title, address string) service.BicycleAxleInterfaceSourceInput {
		return service.BicycleAxleInterfaceSourceInput{
			SourceType:    axleinterfacecatalog.SourceTypeManufacturerProductPage,
			PublisherName: publisher, DocumentTitle: title, SourceURL: address,
			SourceVersion: "Retrieved and inspected " + verifiedCommonBicycleAxleCatalogVersion,
		}
	}
	createHopeManufacturerProductSourceEvidence := func(title, address string) service.BicycleAxleInterfaceSourceInput {
		return createManufacturerProductPageSourceEvidence("Hope Technology", title, "https://www.hopetech.com/"+address)
	}
	createHopeManufacturerDrawingSourceEvidence := func(title, filename string) service.BicycleAxleInterfaceSourceInput {
		source := createHopeManufacturerProductSourceEvidence(title, "_repository/1/documents/"+filename)
		source.SourceType = axleinterfacecatalog.SourceTypeManufacturerDocument
		source.PageReference = "1"
		return source
	}
	front100 := createHopeManufacturerProductSourceEvidence("PRO 5 Front 100mm", "products/hubs/mountain-bike/pro-5-100mm-front/")
	frontBoost := createHopeManufacturerProductSourceEvidence("PRO 5 Boost Front 110mm", "products/hubs/mountain-bike/pro-5-110mm-boost-front/")
	front20Drawing := createHopeManufacturerDrawingSourceEvidence("20mm Front Hubs: Standard vs Boost", "PRO5_20mm_Front_Hub_Fitment_Guide.pdf")
	front20Drawing.SourceURL = "https://www.hopetech.com/webtop/modules/_repository/1/documents/PRO5_20mm_Front_Hub_Fitment_Guide.pdf"
	whiteRear := createManufacturerProductPageSourceEvidence("White Industries", "T11 Rear: axle options and compatibility", "https://www.whiteind.com/product/tll-rear/")
	createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence := func(code, name string, position axleinterfacecatalog.Position, axleType axleinterfacecatalog.AxleType, diameter float64, width int, variant, evidence string, sources ...service.BicycleAxleInterfaceSourceInput) verifiedCommonBicycleAxleInterfaceStandardSeed {
		return verifiedCommonBicycleAxleInterfaceStandardSeed{
			Standard: service.BicycleAxleInterfaceStandardInput{
				StandardCode: code, DisplayName: name, Position: position, AxleType: axleType,
				HubOverLocknutDimensionMM: width, DropoutInterfaceDiameterMM: &diameter,
				InterfaceVariant: variant, Notes: evidence,
			},
			Sources: sources, Evidence: evidence,
		}
	}
	front, rear := axleinterfacecatalog.PositionFront, axleinterfacecatalog.PositionRear
	qr, thru := axleinterfacecatalog.AxleTypeQuickRelease, axleinterfacecatalog.AxleTypeThruAxle
	seeds := []verifiedCommonBicycleAxleInterfaceStandardSeed{
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("front_qr_9x100", "前轮 9×100 mm 快拆", front, qr, 9, 100, "",
			"White Industries T11 Front explicitly lists 9mm x 100mm QR. Diameter is the hub/dropout interface, not the removable skewer. A QR skewer is not supplied by this manufacturer.",
			createManufacturerProductPageSourceEvidence("White Industries", "T11 Front: technical specifications and compatibility", "https://www.whiteind.com/product/t11-front/")),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("front_ta_12x100", "前轮 12×100 mm 筒轴", front, thru, 12, 100, "",
			"Hope PRO 5 Front 100mm lists a 12mm conversion; the assembly drawing identifies HUB482 as the 12mm spacer kit. Alternative end caps must actually be included with the sales SKU to select additional standards.",
			front100, createHopeManufacturerDrawingSourceEvidence("PRO5 Front Hub Assembly: Standard 100mm", "PRO5_Front_Standard.pdf")),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("front_ta_15x100", "前轮 15×100 mm 筒轴", front, thru, 15, 100, "",
			"Hope PRO 5 Front 100mm lists a 15mm conversion; the assembly drawing identifies HUB441 as the 15mm spacer kit.",
			front100, createHopeManufacturerDrawingSourceEvidence("PRO5 Front Hub Assembly: Standard 100mm", "PRO5_Front_Standard.pdf")),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("front_ta_15x110", "前轮 15×110 mm Boost 筒轴", front, thru, 15, 110, "boost",
			"Hope PRO 5 Boost Front 110mm explicitly lists 15mm Boost. This entry describes the ordinary interface; it does not assert compatibility with a separate TORQUE end-cap configuration.", frontBoost),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("front_ta_20x110_standard", "前轮 20×110 mm 筒轴（非 Boost）", front, thru, 20, 110, "standard_20mm_disc_offset_16_4mm",
			"Hope Standard vs Boost fitment drawing explicitly dimensions a 20mm interface and 110mm OLD. Standard rotor offset is 16.4mm; this is a different interface identity from 20x110 Boost.", front20Drawing),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("front_ta_20x110_boost", "前轮 20×110 mm Boost 筒轴", front, thru, 20, 110, "boost_20mm_disc_offset_11_4mm",
			"Hope Standard vs Boost fitment drawing explicitly dimensions a 20mm interface and 110mm OLD. Boost rotor offset is 11.4mm; do not merge with the 16.4mm standard version.", front20Drawing),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("rear_qr_10x130", "后轮 10×130 mm 快拆", rear, qr, 10, 130, "",
			"White Industries T11 Rear explicitly lists 10mm x 130mm QR. Diameter describes the hub/dropout contact. The 130 and 135 axle configurations are alternatives, with only one supplied.", whiteRear),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("rear_qr_10x135", "后轮 10×135 mm 快拆", rear, qr, 10, 135, "",
			"White Industries T11 Rear explicitly lists 10mm x 135mm QR. Diameter describes the hub/dropout contact. The 130 and 135 axle configurations are alternatives, with only one supplied.", whiteRear),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("rear_ta_12x135", "后轮 12×135 mm 筒轴", rear, thru, 12, 135, "",
			"Hope PRO5 Rear Hub Assembly 135mm identifies the 12mm NDS spacer HUB1018-67, separately from QR and X12 end caps.",
			createHopeManufacturerDrawingSourceEvidence("PRO5 Rear Hub Assembly: 135mm", "PRO5_135_Assembly.pdf")),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("rear_ta_12x142", "后轮 12×142 mm 筒轴", rear, thru, 12, 142, "",
			"White Industries MI5 Rear FAQ explicitly lists the 12mm x 142mm thru-axle configuration and compatible replacement axle kits. An optional replacement kit does not imply it is included with every SKU.",
			createManufacturerProductPageSourceEvidence("White Industries", "MI5 Rear: 12mm x 142mm thru-axle FAQ", "https://www.whiteind.com/product/mi5-rear/")),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("rear_ta_12x148", "后轮 12×148 mm Boost 筒轴", rear, thru, 12, 148, "boost",
			"Hope PRO 5 Boost Rear 148mm and its 148mm assembly drawing identify the X12 NDS spacer HUB1018-68.",
			createHopeManufacturerProductSourceEvidence("PRO 5 Boost Rear 148mm", "products/hubs/mountain-bike/pro-5-148mm-boost-rear/"), createHopeManufacturerDrawingSourceEvidence("PRO5 Rear Hub Assembly: 148mm", "PRO5_148_Assembly(1).pdf")),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("rear_ta_12x150", "后轮 12×150 mm DH 筒轴", rear, thru, 12, 150, "",
			"Hope PRO5 Rear Hub Assembly 150mm explicitly identifies the 150mm rear axle and 12mm NDS spacer HUB1018-67.",
			createHopeManufacturerDrawingSourceEvidence("PRO5 Rear Hub Assembly: 150mm", "PRO5_150_Assembly.pdf")),
		createVerifiedAxleInterfaceStandardSeedWithManufacturerEvidence("rear_ta_12x157", "后轮 12×157 mm 筒轴（Super Boost）", rear, thru, 12, 157, "",
			"Hope calls this product PRO 5 Superboost Rear 157mm. Its assembly drawing identifies the 157mm rear axle and X12 spacer. The entry records only the mounting interface, not flange geometry or full drivetrain compatibility.",
			createHopeManufacturerProductSourceEvidence("PRO 5 Superboost Rear 157mm", "products/hubs/mountain-bike/pro-5-157mm-superboost/"), createHopeManufacturerDrawingSourceEvidence("PRO5 Rear Hub Assembly: 157mm", "PRO5_157_Assembly.pdf")),
	}
	for index := range seeds {
		seeds[index].Standard.SortOrder = (index + 1) * 10
	}
	return seeds
}
