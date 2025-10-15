package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
)

func jsonToCSV(jsonData []byte) ([][]string, error) {
	var arr []map[string]any
	if err := json.Unmarshal(jsonData, &arr); err != nil { return nil, err }
	if len(arr) == 0 { return [][]string{}, nil }
	// headers
	headers := []string{}
	for k := range arr[0] { headers = append(headers, k) }
	rows := [][]string{headers}
	for _, obj := range arr {
		row := []string{}
		for _, h := range headers {
			if v, ok := obj[h]; ok { row = append(row, fmt.Sprint(v)) } else { row = append(row, "") }
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func main(){
	data := []byte(`[{"id":1,"name":"a"},{"id":2,"name":"b"}]`)
	rows, err := jsonToCSV(data)
	if err != nil { panic(err) }
	w := csv.NewWriter(os.Stdout)
	defer w.Flush()
	for _, r := range rows { _ = w.Write(r) }
}
