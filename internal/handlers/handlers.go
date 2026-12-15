package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	data, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, "не получилось прочитать HTML-файл", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err = w.Write(data)
	if err != nil {
		http.Error(w, "не удалось отправить ответ", http.StatusInternalServerError)
	}
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "не удалось обработать форму загрузки", http.StatusInternalServerError)
		return
	}
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "файл из формы не получен", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "не удалось прочитать данные файла", http.StatusInternalServerError)
		return
	}

	text := string(data)

	convertedText, err := service.ConvertMorse(text)
	if err != nil {
		http.Error(w, "ошибка конвертации: "+err.Error(), http.StatusInternalServerError)
		return
	}
	timeLocalFile := time.Now().UTC().String()
	timeLocalFile = strings.NewReplacer(":", "-").Replace(timeLocalFile)
	ext := filepath.Ext(header.Filename)
	localFilename := timeLocalFile + ext

	localFile, err := os.Create(localFilename)
	if err != nil {
		http.Error(w, "не удалось создать локальный файл", http.StatusInternalServerError)
		return
	}
	defer localFile.Close()

	_, err = localFile.WriteString(convertedText)
	if err != nil {
		http.Error(w, "не удалось записать данные в локальный файл", http.StatusInternalServerError)
		return
	}

	_, err = w.Write([]byte(convertedText))
	if err != nil {
		http.Error(w, "не удалось отправить результат конвертации", http.StatusInternalServerError)
	}
}
