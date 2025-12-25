package logic

import (
	"bullion/tools/filter"
	"bullion/tools/variable"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func InTimeRange(trxTime, start, end time.Time) bool {
	return (trxTime.After(start) || trxTime.Equal(start)) && (trxTime.Before(end) || trxTime.Equal(end))
}

func ProsesFilterCSV(resultDir, dir string, start, end time.Time) (bool, error) {
	nameFile := fmt.Sprintf("result-%s-%s-%s.csv",
		filepath.Clean(dir),
		start.Format("2006-01-02T15-04-05"),
		end.Format("2006-01-02T15-04-05"),
	)

	fullpath := filepath.Join(resultDir, nameFile)

	if _, err := os.Stat(resultDir); os.IsNotExist(err) {
		err := os.MkdirAll(resultDir, 0755)
		if err != nil {
			return false, fmt.Errorf("failed to make folder : %v", err)
		}
	}

	if _, err := os.Stat(fullpath); err == nil {
		fmt.Printf("Info: Result has be done. Check the result file %s.\n", fullpath)
		return true, nil
	}

	files, _ := filepath.Glob(filepath.Join(dir, "*.csv"))
	var allData []variable.Data

	for _, f := range files {
		dataCSV, err := ReadCSV(f)
		if err != nil {
			return false, err
		}

		for _, d := range dataCSV {
			if InTimeRange(d.TrxDate, start, end) {
				allData = append(allData, d)
			}
		}
	}

	err := ScanResult(fullpath, allData)
	if err != nil {
		return false, err
	}

	return true, nil
}

func ReadCSV(filename string) ([]variable.Data, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	var allData []variable.Data
	for _, rec := range records {
		trxNo, _ := strconv.Atoi(rec[0])
		trxDate, _ := filter.ParseTime(rec[1])
		amount, _ := strconv.Atoi(rec[3])

		allData = append(allData, variable.Data{
			TrxNo:     trxNo,
			TrxDate:   trxDate,
			TrxDetail: rec[2],
			Amount:    amount,
		})
	}

	return allData, nil
}

func ScanResult(path string, data []variable.Data) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	writer := csv.NewWriter(f)
	defer writer.Flush()

	for _, d := range data {
		row := []string{
			strconv.Itoa(d.TrxNo),
			d.TrxDate.Format(time.RFC3339),
			d.TrxDetail,
			strconv.Itoa(d.Amount),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}
