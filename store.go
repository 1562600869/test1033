package main

import (
	"encoding/json"
	"os"
)

const dataFile = "assets.json"

func LoadAssets() ([]Asset, error) {
	data, err := os.ReadFile(dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Asset{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []Asset{}, nil
	}
	var assets []Asset
	if err := json.Unmarshal(data, &assets); err != nil {
		return nil, err
	}
	return assets, nil
}

func SaveAssets(assets []Asset) error {
	data, err := json.MarshalIndent(assets, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, data, 0644)
}

func NextID(assets []Asset) int {
	maxID := 0
	for _, a := range assets {
		if a.ID > maxID {
			maxID = a.ID
		}
	}
	return maxID + 1
}

func FindAssetByID(assets []Asset, id int) (*Asset, int) {
	for i := range assets {
		if assets[i].ID == id {
			return &assets[i], i
		}
	}
	return nil, -1
}
