package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// func (a *App) OnFileDrop(ctx context.Context, callback func(x, y int, paths []string)) {
func (a *App) OnFileDrop(x, y int, paths []string) {
	fmt.Println(paths)
}

func (a *App) GetFiles() ([]string, error) {
	dialogOptions := runtime.OpenDialogOptions{
		Title: "Select files",
	}
	return runtime.OpenMultipleFilesDialog(a.ctx, dialogOptions)
}

func (a *App) SelectSavePath() (string, error) {
	filterOptions := []runtime.FileFilter{{
		DisplayName: "CSV Files (*.csv)",
		Pattern:     "*.csv",
	}}
	dialogOptions := runtime.SaveDialogOptions{
		DefaultFilename: "data.csv",
		Title:           "Select save path",
		Filters:         filterOptions,
	}
	return runtime.SaveFileDialog(a.ctx, dialogOptions)
}

type FileInfo struct {
	Path  string `json:"path"`
	Label string `json:"label"`
}

type JvData struct {
	eff float32
	voc float32
	jsc float32
	ff  float32
}

type LabeledJvData struct {
	label string
	data  JvData
}

func (a *App) Run(files []FileInfo, save_path string) error {
	data := make([]LabeledJvData, len(files))
	// TODO: collect errors and associate with path to return them.
	for i, file := range files {
		file_data, err := extractFileData(filepath.Clean(file.Path))
		if err != nil {
			panic(err)
		}

		data[i] = LabeledJvData{
			label: file.Label,
			data:  file_data,
		}
	}

	err := writeData(save_path, data)
	if err != nil {
		panic(err)
	}
	return nil
}

func writeData(path string, data []LabeledJvData) error {
	file, err := os.Create(path)
	if err != nil {
		log.Fatalf("failed to create file: %v", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	writer.UseCRLF = true
	defer writer.Flush()

	header := []string{"label", "eff [%]", "ff [%]", "voc [mV]", "jsc [mA/cm2]"}
	if err := writer.Write(header); err != nil {
		log.Fatalf("failed to write header: %v", err)
	}

	records := make([][]string, 0, len(data))
	for _, datum := range data {
		eff := strconv.FormatFloat(float64(datum.data.eff), 'f', -1, 32)
		ff := strconv.FormatFloat(float64(datum.data.ff), 'f', -1, 32)
		voc := strconv.FormatFloat(float64(datum.data.voc), 'f', -1, 32)
		jsc := strconv.FormatFloat(float64(datum.data.jsc), 'f', -1, 32)
		record := []string{datum.label, eff, ff, voc, jsc}
		records = append(records, record)
	}

	for _, record := range records {
		if err := writer.Write(record); err != nil {
			log.Fatalf("failed to write record: %v", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		log.Fatalf("error flushing writer: %v", err)
	}

	return nil
}

func extractFileData(path string) (JvData, error) {
	const pattern_eff string = `EFF\s+(\d+(?:\.\d+)?)\s+%`
	const pattern_ff string = `FF\s+(\d+(?:\.\d+)?)\s+%`
	const pattern_voc string = `Voc\s+(\d+(?:\.\d+)?)\s+mV`
	const pattern_jsc string = `Jsc\s+(\d+(?:\.\d+)?)\s+mA/cm2`
	re_eff := regexp.MustCompile(pattern_eff)
	re_ff := regexp.MustCompile(pattern_ff)
	re_voc := regexp.MustCompile(pattern_voc)
	re_jsc := regexp.MustCompile(pattern_jsc)

	info, err := os.Stat(path)
	if err != nil {
		return JvData{}, err
	}
	if info.IsDir() {
		return JvData{}, errors.New("path is a directory")
	}

	file, err := os.Open(path)
	if err != nil {
		return JvData{}, err
	}
	defer file.Close()

	data := JvData{}
	set_eff := false
	set_ff := false
	set_voc := false
	set_jsc := false
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if set_eff && set_ff && set_voc && set_jsc {
			break
		}
		line := scanner.Text()

		match_eff := re_eff.FindStringSubmatch(line)
		if len(match_eff) > 0 {
			value, err := strconv.ParseFloat(match_eff[1], 32)
			if err != nil {
				panic(err)
			}
			data.eff = float32(value)
			set_eff = true
			continue
		}

		match_ff := re_ff.FindStringSubmatch(line)
		if len(match_ff) > 0 {
			value, err := strconv.ParseFloat(match_ff[1], 32)
			if err != nil {
				panic(err)
			}
			data.ff = float32(value)
			set_ff = true
			continue
		}

		match_voc := re_voc.FindStringSubmatch(line)
		if len(match_voc) > 0 {
			value, err := strconv.ParseFloat(match_voc[1], 32)
			if err != nil {
				panic(err)
			}
			data.voc = float32(value)
			set_voc = true
			continue
		}

		match_jsc := re_jsc.FindStringSubmatch(line)
		if len(match_jsc) > 0 {
			value, err := strconv.ParseFloat(match_jsc[1], 32)
			if err != nil {
				panic(err)
			}
			data.jsc = float32(value)
			set_jsc = true
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		return JvData{}, err
	}

	if !set_eff || !set_ff || !set_voc || !set_jsc {
		return JvData{}, errors.New("could not collect all data")
	}

	return data, nil
}
