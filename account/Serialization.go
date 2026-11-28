package account

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

func Serialize() error {
	path, err := getConfigFilePath()
	// 0644 is default file permissions; maybe an enum will be made later
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)

	if err != nil {
		return err
	}

	accounts := slices.Collect(maps.Values(Registry))

	fileBuf := jsonBuf{}
	for _, account := range accounts {
		// fmt.Printf("in serialization: %v\n", account)
		courseAliases := []courseAlias{}
		for alias, id := range account.CourseAliases {
			courseAliases = append(courseAliases, courseAlias{alias, id})
		}
		fileBuf.Accounts = append(fileBuf.Accounts, accountBuf{
			account.Name, account.Token, account.Url, courseAliases})
	}
	fileBuf.ActiveAccount, _ = GetActiveAccount()

	byteBuf, err := json.Marshal(fileBuf)
	if err != nil {
		return err
	}

	_, err = file.Write(byteBuf)
	if err != nil {
		return err
	}

	return nil
}

func Deserialize() error {
	path, err := getConfigFilePath()
	if err != nil {
		return err
	}

	byteBuf, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	fileBuf := jsonBuf{}
	if err := json.Unmarshal(byteBuf, &fileBuf); err != nil {
		return err
	}

	for _, accountBuf := range fileBuf.Accounts {
		account := Register(accountBuf.Name, accountBuf.Token, accountBuf.Url)
		for _, courseAlias := range accountBuf.CourseAliases {
			ok := account.AddCourseAlias(courseAlias.Alias, courseAlias.Id)
			if !ok {
				return fmt.Errorf("course id '%v' is not valid", courseAlias.Id)
			}
		}
	}
	ok := SetActiveAccount(fileBuf.ActiveAccount)
	// empty default account silently does nothing
	if !ok && defaultAccount != "" {
		return fmt.Errorf("Account '%v' does not exist; cannot use as default", fileBuf.ActiveAccount)
	}

	return nil
}

func getConfigFilePath() (string, error) {
	configDir, ok := os.LookupEnv("LINVAS_SOURCE_LOCATION")
	if !ok {
		configDir, ok = os.LookupEnv("HOME")
		if !ok {
			return "", fmt.Errorf("Dude, you don't even have a HOME environment variable")
		}
	}

	path := filepath.Join(configDir, ".linvas.json")
	return path, nil
}

type jsonBuf struct {
	Accounts      []accountBuf `json:"accounts"`
	ActiveAccount string       `json:"active_account"`
}

type accountBuf struct {
	Name          string        `json:"name"`
	Token         string        `json:"token"`
	Url           string        `json:"url"`
	CourseAliases []courseAlias `json:"course_aliases"`
}

type courseAlias struct {
	Alias string `json:"alias"`
	Id    Id     `json:"id"`
}
