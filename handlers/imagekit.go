package handlers

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hobbyhop-api/models"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

func UploadImage(c *gin.Context) {
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No image file provided"})
		return
	}
	defer file.Close()

	// Read file content
	fileBytes, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read file"})
		return
	}

	// Get ImageKit config
	config := models.ImageKitConfig{
		PublicKey:    os.Getenv("IMAGEKIT_PUBLIC_KEY"),
		PrivateKey:   os.Getenv("IMAGEKIT_PRIVATE_KEY"),
		URLEndpoint:  os.Getenv("IMAGEKIT_URL_ENDPOINT"),
		UploadFolder: os.Getenv("IMAGEKIT_UPLOAD_FOLDER"),
	}

	if config.PublicKey == "" || config.PrivateKey == "" || config.URLEndpoint == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ImageKit configuration missing"})
		return
	}

	// Upload to ImageKit
	response, err := uploadToImageKit(fileBytes, header.Filename, config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to upload image: %v", err)})
		return
	}

	c.JSON(http.StatusOK, response)
}

func uploadToImageKit(fileBytes []byte, filename string, config models.ImageKitConfig) (*models.ImageUploadResponse, error) {
	// Create multipart form
	var b bytes.Buffer
	writer := multipart.NewWriter(&b)

	// Add file
	fileWriter, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	_, err = fileWriter.Write(fileBytes)
	if err != nil {
		return nil, err
	}

	// Add filename
	err = writer.WriteField("fileName", filename)
	if err != nil {
		return nil, err
	}

	// Add folder if specified
	if config.UploadFolder != "" {
		err = writer.WriteField("folder", config.UploadFolder)
		if err != nil {
			return nil, err
		}
	}

	// Close writer
	err = writer.Close()
	if err != nil {
		return nil, err
	}

	// Create request
	req, err := http.NewRequest("POST", "https://upload.imagekit.io/api/v1/files/upload", &b)
	if err != nil {
		return nil, err
	}

	// Set headers
	req.Header.Set("Content-Type", writer.FormDataContentType())
	
	// Set authorization header
	auth := base64.StdEncoding.EncodeToString([]byte(config.PrivateKey + ":"))
	req.Header.Set("Authorization", "Basic "+auth)

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read response
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ImageKit API error: %s", string(responseBody))
	}

	// Parse response
	var uploadResponse models.ImageUploadResponse
	err = json.Unmarshal(responseBody, &uploadResponse)
	if err != nil {
		return nil, err
	}

	return &uploadResponse, nil
}

func GetImageKitAuthParams(c *gin.Context) {
	publicKey := os.Getenv("IMAGEKIT_PUBLIC_KEY")
	urlEndpoint := os.Getenv("IMAGEKIT_URL_ENDPOINT")

	if publicKey == "" || urlEndpoint == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ImageKit configuration missing"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"publicKey":   publicKey,
		"urlEndpoint": urlEndpoint,
	})
}