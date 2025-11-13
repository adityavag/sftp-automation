package utils

import (
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func DownloadAndInsertFiles() {
	start := time.Now()
	log.Printf("[JOB START] Starting SFTP download job at %s", start.Format(time.RFC3339))

	client, err := ConnectToSFTP()
	if err != nil {
		log.Printf("[ERROR] SFTP connection failed: %v", err)
		return
	}
	defer client.Close()

	files, err := client.ReadDir(SftpDir)
	if err != nil {
		log.Printf("[ERROR] Unable to read remote directory %s: %v", SftpDir, err)
		return
	}

	if len(files) == 0 {
		log.Println("[INFO] No files found in remote directory.")
		return
	}

	for _, file := range files {
		if file.IsDir() {
			log.Printf("[SKIP] Skipping directory: %s", file.Name())
			continue
		}

		remotePath := filepath.Join(SftpDir, file.Name())
		localPath := filepath.Join(LocalDir, file.Name())

		// decide table name early
		tableName := ""
		if strings.HasPrefix(file.Name(), "C_") {
			tableName = "shinch_short_url_click"
		} else if strings.HasPrefix(file.Name(), "SMS_Detail_Report_") {
			tableName = "shinch_campaign_report"
		} else {
			log.Printf("[WARN] Unknown file prefix for %s. Skipping.", file.Name())
			continue
		}

		// Download file first, then insert (same behavior for all files)
		log.Printf("[INFO] Downloading %s → %s", remotePath, localPath)

		srcFile, err := client.Open(remotePath)
		if err != nil {
			log.Printf("[WARN] Connection lost while opening %s, reconnecting...", file.Name())
			client.Close()
			client, err = ConnectToSFTP()
			if err != nil {
				log.Printf("[ERROR] Reconnection failed: %v", err)
				continue
			}
			srcFile, err = client.Open(remotePath)
			if err != nil {
				log.Printf("[ERROR] Failed to open remote file %s even after reconnect: %v", file.Name(), err)
				continue
			}
		}

		dstFile, err := os.Create(localPath)
		if err != nil {
			log.Printf("[ERROR] Failed to create local file %s: %v", localPath, err)
			srcFile.Close()
			continue
		}

		_, err = io.Copy(dstFile, srcFile)
		dstFile.Close()
		srcFile.Close()
		if err != nil {
			log.Printf("[ERROR] Failed to copy file %s: %v", file.Name(), err)
			continue
		}

		log.Printf("[SUCCESS] Downloaded: %s", file.Name())

		// Open DB connection after download is complete
		db, err := ConnectToDB()
		if err != nil {
			log.Printf("[ERROR] DB connection failed for %s: %v", file.Name(), err)
			continue
		}

		// Insert data into DB after file is completely downloaded
		log.Printf("[INFO] Starting database insertion for %s into table %s", file.Name(), tableName)
		if err := InsertDataToDB(db, localPath, tableName); err != nil {
			log.Printf("[ERROR] Failed to insert %s into %s: %v", file.Name(), tableName, err)
		} else {
			log.Printf("[SUCCESS] Inserted data from %s into %s", file.Name(), tableName)
		}
		db.Close()
	}

	log.Printf("[JOB COMPLETE] SFTP download and DB insertion job completed in %v", time.Since(start))
}

