package utils

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectToDB() (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", DbUser, DbPassword, DbHost, DbPort, DbName)
	log.Printf("[INFO] Connecting to database %s at %s:%s...", DbName, DbHost, DbPort)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Printf("[ERROR] Failed to open database connection: %v", err)
		return nil, err
	}
	log.Printf("[INFO] Successfully connected to the database: %s", DbName)
	return db, db.Ping()
}

func InsertDataToDB(db *sql.DB, filePath, tableName string) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("[ERROR] Failed to open file %s: %v", filePath, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf("[ERROR] Failed to read CSV header from %s: %v", filePath, err)
	}
	numCols := len(header)

	log.Printf("[INFO] CSV header has %d columns. Inserting into table %s", numCols, tableName)

	placeholders := strings.Repeat("?, ", numCols-1) + "?"
	columns := strings.Join(header, ", ")
	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", tableName, columns, placeholders)

	stmt, err := db.Prepare(query)
	if err != nil {
		return fmt.Errorf("[ERROR] Failed to prepare insert statement: %v", err)
	}
	defer stmt.Close()

	rowNum := 1
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Printf("[WARN] Skipping row %d due to read error: %v", rowNum, err)
			rowNum++
			continue
		}

		if len(record) != numCols {
			log.Printf("[WARN] Skipping row %d due to column mismatch: expected %d, got %d", rowNum, numCols, len(record))
			rowNum++
			continue
		}

		values := make([]interface{}, numCols)
		for i, v := range record {
			values[i] = v
		}

		if _, err := stmt.Exec(values...); err != nil {
			log.Printf("[ERROR] Failed to insert row %d: %v", rowNum, err)
		} else {
			log.Printf("[INFO] Successfully inserted row %d", rowNum)
		}

		rowNum++
	}

	log.Printf("[INFO] Finished inserting data from file %s into table %s", filePath, tableName)
	return nil
}

