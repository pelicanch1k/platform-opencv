package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

const port = ":8080"

// Пути к директориям
const (
	uploadsDir    = "uploads"
	originalDir   = "uploads/original"
	processedDir  = "uploads/processed"

	pythonScript  = "../opencv-service/main.py"
	pythonExe     = "../opencv-service/venv/Scripts/python.exe"  // Windows
)

func initDirectories() error {
	dirs := []string{uploadsDir, originalDir, processedDir}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			return fmt.Errorf("failed to create directory %s: %v", dir, err)
		}
	}
	return nil
}

func processImageWithPython(inputPath, outputPath string) error {
	// Проверяем что входной файл существует
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return fmt.Errorf("input file not found: %s", inputPath)
	}

	// Запускаем Python скрипт
	cmd := exec.Command(pythonExe, pythonScript, inputPath, outputPath)
	
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("python script failed: %v, stderr: %s", err, stderr.String())
	}

	// Проверяем что выходной файл создан
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		return fmt.Errorf("output file not created: %s", outputPath)
	}

	fmt.Println("Python output:", stdout.String())
	return nil
}

func main() {
	// Инициализируем директории
	if err := initDirectories(); err != nil {
		fmt.Printf("Error initializing directories: %v\n", err)
		os.Exit(1)
	}

	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowHeaders: "Origin, Content-Type, Accept",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	app.Post("/upload", func(c *fiber.Ctx) error {
		// Получаем файл
		file, err := c.FormFile("image")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "no file uploaded",
			})
		}

		fmt.Printf("Received file: %s (size: %d bytes)\n", file.Filename, file.Size)

		// Путь для сохранения оригинала
		originalPath := filepath.Join(originalDir, file.Filename)
		
		// Сохраняем оригинал
		if err := c.SaveFile(file, originalPath); err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "failed to save original file",
				"details": err.Error(),
			})
		}

		fmt.Printf("✅ Saved original: %s\n", originalPath)

		// Формируем путь для обработанного файла
		ext := filepath.Ext(file.Filename)
		nameWithoutExt := file.Filename[:len(file.Filename)-len(ext)]
		processedFilename := fmt.Sprintf("%s_gray%s", nameWithoutExt, ext)
		processedPath := filepath.Join(processedDir, processedFilename)

		// Обрабатываем через Python
		if err := processImageWithPython(originalPath, processedPath); err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "failed to process image",
				"details": err.Error(),
			})
		}

		fmt.Printf("✅ Processed image: %s\n", processedPath)

		// Читаем обработанное изображение
		processedImage, err := os.ReadFile(processedPath)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "failed to read processed image",
				"details": err.Error(),
			})
		}

		// Возвращаем обработанное изображение
		c.Set("Content-Type", "image/jpeg")
		c.Set("Content-Disposition", fmt.Sprintf("inline; filename=%s", processedFilename))
		return c.Send(processedImage)
	})

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		// Проверяем что Python скрипт существует
		_, pythonExists := os.Stat(pythonScript)
		
		return c.JSON(fiber.Map{
			"status": "ok",
			"python_script_exists": pythonExists == nil,
			"directories": fiber.Map{
				"original": originalDir,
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
			fmt.Println("✅ Uploads directory removed")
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
