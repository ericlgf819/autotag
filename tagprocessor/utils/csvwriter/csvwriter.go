package csvwriter

import (
	"encoding/csv"
	"os"
)

func (simpleWriter *SimpleCSVWriter) SetDelimiter(delimiter int32) {
	simpleWriter.delimiter = delimiter
}

func (simpleWriter *SimpleCSVWriter) GetDelimiter() int32 {
	return simpleWriter.delimiter
}

func (simpleWriter *SimpleCSVWriter) WriteFile(path string, content [][]string) error {
	simpleWriter.setDefaultDelimiterIfNil()

	file, err := createFileIfNotExist(path)
	if err != nil {
		return err
	}
	defer file.Close()

	err = simpleWriter.writeAll(content, file)
	if err != nil {
		return err
	}

	return nil
}

func (simpleWriter *SimpleCSVWriter) writeAll(content [][]string, file *os.File) error {
	csvWriter := csv.NewWriter(file)
	csvWriter.Comma = simpleWriter.GetDelimiter()

	err := csvWriter.WriteAll(content)
	if err != nil {
		return err
	}

	csvWriter.Flush()
	if err := csvWriter.Error(); err != nil {
		return err
	}
	return nil
}

func createFileIfNotExist(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDWR|os.O_TRUNC|os.O_CREATE, 0o644)
}

func (simpleWriter *SimpleCSVWriter) setDefaultDelimiterIfNil() {
	if simpleWriter.delimiter == 0 {
		simpleWriter.delimiter = ','
	}
}
