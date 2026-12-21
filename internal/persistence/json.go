package persistence

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"example.com/go-practice-01/internal/tasks"
)

func Load(path string) (tasks.State, error) {
	data, err := os.ReadFile(path) // Прочитайте файл через os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return tasks.State{NextID: 1}, nil
	}
	// Обработка прочих ошибок
	if err != nil {
		return tasks.State{}, fmt.Errorf("Чтение файла %s: %w", path, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data)) // Преобразует текст JSON в значение GO
	decoder.DisallowUnknownFields()

	var state tasks.State
	if err := decoder.Decode(&state); err != nil { // Преобразование байт в tasks.State и обработка ошибки некорретных данных
		return tasks.State{}, fmt.Errorf("Некорректный JSON в %s: %w", path, err)
	}

	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return tasks.State{}, fmt.Errorf("В файле %s больше одного JSON-документа", path)
	}

	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return tasks.State{}, fmt.Errorf("Некорректные данные в %s: %w", path, err)
	}
	return state, nil

}

func Save(path string, state tasks.State) error {
	if err := tasks.NewMemoryStore().Restore(state); err != nil {
		return fmt.Errorf("Cохранение отклонено: %w", err)
	}

	data, err := json.MarshalIndent(state, "", "  ") // Преобразует значение Go в текст JSON с отступами
	if err != nil {
		return fmt.Errorf("Преобразование данных: %w", err)
	}
	data = append(data, '\n') // Перевод строки

	tmp, err := os.CreateTemp(filepath.Dir(path), ".tasks-*.tmp") // Создаем временный файл
	if err != nil {
		return fmt.Errorf("Временный файл: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("Запись во временный файл: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("Синхронизация: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("Закрытие временного файла: %w", err)
	}

	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("Замена файла %s: %w", path, err)
	}
	return nil
}
