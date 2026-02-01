package main

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

const port = ":8080"

// Directories
const (
	uploadsDir   = "uploads"
	originalDir  = "uploads/original"
	processedDir = "uploads/processed"
)

// OpenCV service URL (configurable via environment variable)
var opencvServiceURL = getEnv("OPENCV_SERVICE_URL", "http://localhost:5000")

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func initDirectories() error {
	dirs := []string{uploadsDir, originalDir, processedDir}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			return fmt.Errorf("failed to create directory %s: %v", dir, err)
		}
	}
	return nil
}

func processImageWithOpenCVService(imageData []byte, filename string) ([]byte, error) {
	// Create multipart form
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("image", filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %v", err)
	}

	if _, err := part.Write(imageData); err != nil {
		return nil, fmt.Errorf("failed to write image data: %v", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close writer: %v", err)
	}

	// Send request to opencv-service
	url := opencvServiceURL + "/process"
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request to opencv-service: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("opencv-service returned error: %d - %s", resp.StatusCode, string(body))
	}

	// Read processed image
	processedData, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	return processedData, nil
}

func main() {
	// Initialize directories
	if err := initDirectories(); err != nil {
		fmt.Printf("Error initializing directories: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Using OpenCV service at: %s\n", opencvServiceURL)

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	app.Post("/upload", func(c *fiber.Ctx) error {
		// Get file
		file, err := c.FormFile("image")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "no file uploaded",
			})
		}

		fmt.Printf("Received file: %s (size: %d bytes)\n", file.Filename, file.Size)

		// Open the uploaded file
		src, err := file.Open()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   "failed to open uploaded file",
				"details": err.Error(),
			})
		}
		defer src.Close()

		// Read file data
		imageData, err := io.ReadAll(src)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   "failed to read uploaded file",
				"details": err.Error(),
			})
		}

		// Save original
		originalPath := filepath.Join(originalDir, file.Filename)
		if err := os.WriteFile(originalPath, imageData, 0644); err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   "failed to save original file",
				"details": err.Error(),
			})
		}

		fmt.Printf("Saved original: %s\n", originalPath)

		// Process image through opencv-service
		processedData, err := processImageWithOpenCVService(imageData, file.Filename)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   "failed to process image",
				"details": err.Error(),
			})
		}

		// Save processed image
		ext := filepath.Ext(file.Filename)
		nameWithoutExt := file.Filename[:len(file.Filename)-len(ext)]
		processedFilename := fmt.Sprintf("%s_gray%s", nameWithoutExt, ext)
		processedPath := filepath.Join(processedDir, processedFilename)

		if err := os.WriteFile(processedPath, processedData, 0644); err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error":   "failed to save processed image",
				"details": err.Error(),
			})
		}

		fmt.Printf("Processed image: %s\n", processedPath)

		// Return processed image
		c.Set("Content-Type", "image/jpeg")
		c.Set("Content-Disposition", fmt.Sprintf("inline; filename=%s", processedFilename))
		return c.Send(processedData)
	})

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		// Check opencv-service health
		resp, err := http.Get(opencvServiceURL + "/health")
		opencvHealthy := err == nil && resp.StatusCode == http.StatusOK
		if resp != nil {
			resp.Body.Close()
		}

		return c.JSON(fiber.Map{
			"status":                "ok",
			"opencv_service_url":    opencvServiceURL,
			"opencv_service_health": opencvHealthy,
			"directories": fiber.Map{
				"original":  originalDir,
				"processed": processedDir,
			},
		})
	})

	// Graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

		sig := <-sigChan
		fmt.Printf("\nReceived signal: %v\n", sig)
		fmt.Println("Shutting down server...")

		fmt.Println("Cleaning up uploads directory...")
		if err := os.RemoveAll(uploadsDir); err != nil {
			fmt.Printf("Error removing uploads directory: %v\n", err)
		} else {
			fmt.Println("Uploads directory removed")
		}

		if err := app.Shutdown(); err != nil {
			fmt.Printf("Error during shutdown: %v\n", err)
		}

		os.Exit(0)
	}()

	if err := app.Listen(port); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
}
