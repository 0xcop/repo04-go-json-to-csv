package main

import "testing"

func TestJsonToCSV(t *testing.T){
	data := []byte(`[{"id":1,"name":"a"},{"id":2,"name":"b"}]`)
	rows, err := jsonToCSV(data)
	if err != nil { t.Fatal(err) }
	if len(rows) != 3 { t.Fatalf("expected 3 rows, got %d", len(rows)) }
}
