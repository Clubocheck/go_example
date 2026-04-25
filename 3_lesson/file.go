package main

import (
	"archive/zip"
	"encoding/csv"
	"fmt"
)

type ZipFinder struct {
	ZipPath       string
	FoundFilePath string
	FoundFileData [][]string
}

func (zipTask *ZipFinder) EmptyChecker() bool {
	if zipTask.FoundFileData[0][0][0] == 0 {
		return true
	}
	return false

}
func (zipTask *ZipFinder) FindFileInZip() error {
	zipReader, err := zip.OpenReader(zipTask.ZipPath)
	if err != nil {
		return err
	}
	defer zipReader.Close()
	for _, file := range zipReader.File {

		zipTask.FoundFilePath = file.Name

		if file.FileInfo().IsDir() {
			continue
		}

		f, err := file.Open()
		if err != nil {
			return err
		}

		r := csv.NewReader(f)

		zipTask.FoundFileData, err = r.ReadAll()
		if err != nil {
			f.Close()
			continue
		}
		//fmt.Printf("path: %s, size: %d, data: %v\n", file.Name, file.UncompressedSize64, zipTask.FoundFileData)

		if zipTask.EmptyChecker() {
			zipTask.FoundFilePath = ""
			zipTask.FoundFileData = nil
			f.Close()
			continue
		}

		/*fmt.Println(len(zipTask.FoundFileData))
		fmt.Println(len(zipTask.FoundFileData[0]))



		for i := 0; i < len(zipTask.FoundFileData); i++ {
			for j := 0; j < len(zipTask.FoundFileData[i]); j++ {
				zipTask.FoundFileData[i][j] = "1"
			}
		}*/

		f.Close()

		return nil
	}
	return fmt.Errorf("no file found in zip archive")
}

func file() {
	zt := ZipFinder{ZipPath: "C:\\Users\\Dina\\Downloads\\task.zip"}
	err := zt.FindFileInZip()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(zt.FoundFileData[4][2])

	/*fmt.Println("Found data in file in zip:", zt.FoundFileData)
	fmt.Println("Found file in zip:", zt.FoundFilePath)*/
}
