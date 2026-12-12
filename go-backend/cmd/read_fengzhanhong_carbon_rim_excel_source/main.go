package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/xuri/excelize/v2"
)

func main() {
	workbook, err := excelize.OpenFile(`C:\Users\P16V\Desktop\WIEL\风展红车圈产品截型图目录 -  的副本.xlsx`)
	if err != nil {
		log.Fatal(err)
	}
	defer workbook.Close()
	for _, sheetName := range workbook.GetSheetList() {
		rows, err := workbook.GetRows(sheetName, excelize.Options{RawCellValue: true})
		if err != nil {
			log.Fatal(err)
		}
		encodedRows, err := json.Marshal(rows)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s\t%s\n", sheetName, encodedRows)
	}
}
