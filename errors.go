package bunnystorage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	ChecksumErrorMessage        = "Unable to upload file: Exception when writing file: Checksum missmatch, skipping commit"
	DeleteDirectoryErrorMessage = "Unable to delete directory. Directory might not be empty"
)

var ObjectNotFound = errors.New("bunnystorage: object was not found")
var DescribeOnDirectory = errors.New("bunnystorage: can not use Describe on a directory")
var ListOnFile = errors.New("bunnystorage: can only use List on a directory")

type AuthError struct {
	Zone string
}

func (e *AuthError) Error() string {
	return fmt.Sprintf("bunnystorage: authentication failed for storage zone: %s", e.Zone)
}

type BunnyError struct {
	StatusCode int
	Message    string
}

func (e *BunnyError) Error() string {
	return fmt.Sprintf("bunnystorage: %d %s: %s", e.StatusCode, http.StatusText(e.StatusCode), e.Message)
}

type ChecksumError struct {
	Path string
}

func (e *ChecksumError) Error() string {
	return fmt.Sprintf("bunnystorage: checksum verification failed for: '%s'", e.Path)
}

type DeleteDirectoryError struct {
	Path string
}

func (e *DeleteDirectoryError) Error() string {
	return fmt.Sprintf("bunnystorage: unable to delete '%s', directory might not be empty", e.Path)
}

func parseError(resp *http.Response, path string) error {
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	message := strings.TrimSpace(string(body))

	var msg struct {
		Msg string `json:"Message"`
	}
	if json.Unmarshal(body, &msg) == nil && msg.Msg != "" {
		message = msg.Msg
	}

	switch message {
	case ChecksumErrorMessage:
		return &ChecksumError{Path: path}
	case DeleteDirectoryErrorMessage:
		return &DeleteDirectoryError{Path: path}
	case "":
		message = "empty message"
	}

	return &BunnyError{StatusCode: resp.StatusCode, Message: message}
}
