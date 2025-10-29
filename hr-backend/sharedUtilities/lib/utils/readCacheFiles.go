package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type CacheData struct {
	FilePath string                 `json:"file_path"`
	Data     map[string]interface{} `json:"data"`
}

func GetCacheData(cacheFile string) (*CacheData, error) {

	defer PanicHandler(true, false, "Panic Error encountered in GetCacheData function in readcachefile file")

	if cacheFile == "" {
		path := filepath.Join(GetProjectRootPath(), "/logs/NSDdata.cache")
		fmt.Println("cacheFile path is empty!! default path is ", path)
		cacheFile = path
	}

	data := make(map[string]interface{})

	// Check if the file exists and is not empty
	fileInfo, err := os.Stat(cacheFile)
	if os.IsNotExist(err) || fileInfo.Size() == 0 {
		fmt.Println("file not exist")
		return &CacheData{
			FilePath: cacheFile,
			Data:     data,
		}, errors.New("file not exist")
	}

	// Read the cache file
	fileContent, err := os.ReadFile(cacheFile)
	if err != nil {
		return nil, err
	}

	// Decode the file contents into the data map
	err = json.Unmarshal(fileContent, &data)
	if err != nil {
		return nil, err
	}

	return &CacheData{
		FilePath: cacheFile,
		Data:     data,
	}, nil
}
