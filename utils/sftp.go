package utils

import (
	"fmt"
	"log"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

func ConnectToSFTP() (*sftp.Client, error) {
	log.Printf("[INFO] Attempting to connect to SFTP server %s:%d...", SftpHost, SftpPort)
	sshConfig := &ssh.ClientConfig{
		User: SftpUser,
		Auth: []ssh.AuthMethod{
			ssh.Password(SftpPassword),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         60 * time.Second,
	}
	addr := fmt.Sprintf("%s:%d", SftpHost, SftpPort)

	conn, err := ssh.Dial("tcp", addr, sshConfig)

	if err != nil {
		log.Printf("[ERROR] Failed to dial SSH: %v", err)
		return nil, err
	}

	client, err := sftp.NewClient(conn)
	if err != nil {
		log.Printf("[ERROR] Failed to create SFTP client: %v", err)
		return nil, err
	}
	log.Printf("[INFO] Successfully connected to SFTP server: %s:%d", SftpHost, SftpPort)

	return client, nil
}

