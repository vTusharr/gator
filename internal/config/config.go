package config

import (
	
	"os"
	"path/filepath"

	"encoding/json"
)


type Config struct {

	Url *string `json:"db_url"`
	Curr_user *string `json:"current_user_name"`
}

func (c *Config) Setuser(n string) error{

	home, err := os.UserHomeDir()
		if err != nil {
			return  err
		}

		fpath := filepath.Join(home, configFileName)

		file, err := os.ReadFile(fpath)
		if err != nil {
			return  err
		}

		var config Config
		if err := json.Unmarshal(file, &config); err != nil {
			return err
		}

	config.Curr_user=&n
	c.Curr_user=&n

	data,_:=json.Marshal(config)

	os.WriteFile(fpath,data ,0666)


	return nil
}


func Read() (Config, error) {
	home, err := os.UserHomeDir()
		if err != nil {
			return Config{}, err
		}

		fpath := filepath.Join(home, configFileName)

		file, err := os.ReadFile(fpath)
		if err != nil {
			return Config{}, err
		}

		var config Config
		if err := json.Unmarshal(file, &config); err != nil {
			return Config{}, err
		}

		return config, nil
}
