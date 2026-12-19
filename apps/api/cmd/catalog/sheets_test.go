package main

import (
	"bytes"
	"os"
	"testing"
)

func TestSheetSnapshot(t *testing.T) {
	data, err := os.ReadFile("../../../../database/seeds/sheets.csv")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := loadPlacements(data)
	if err != nil {
		t.Fatal(err)
	}
	byTitle := map[string]string{}
	for _, r := range rows {
		byTitle[r[0].(string)+"/"+r[3].(string)] = r[4].(string)
	}
	for _, pair := range [][2]string{
		{"revision/Two Sum", "striver/2Sum Problem"},
		{"revision/Maximum Subarray", "babbar/Kadane's Algo"},
		{"revision/Merge Intervals", "striver/Merge Overlapping Intervals"},
	} {
		if byTitle[pair[0]] == "" || byTitle[pair[0]] != byTitle[pair[1]] {
			t.Errorf("mismatched aliases: %v", pair)
		}
	}
	if byTitle["patterns/Search in Rotated Sorted Array"] != "leetcode:search-in-rotated-sorted-array-ii" || byTitle["revision/Search in Rotated Sorted Array"] != "leetcode:search-in-rotated-sorted-array" {
		t.Error("lost rotated-array distinction")
	}
	for _, bad := range [][]byte{
		bytes.Replace(data, []byte("https://leetcode.com"), []byte("https://invalid.example"), 1),
		bytes.Replace(data, []byte("revision,Arrays,1,"), []byte("revision,Arrays,2,"), 1),
		data[:bytes.LastIndexByte(bytes.TrimSpace(data), '\n')],
	} {
		if _, err := loadPlacements(bad); err == nil {
			t.Fatal("invalid snapshot accepted")
		}
	}
}
