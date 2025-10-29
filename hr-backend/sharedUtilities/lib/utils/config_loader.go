package utils

import (
	"os"

	"github.com/jacobstr/confer"
)

// Environment variable
var Environment string
var configuration *confer.Config
var secrets *confer.Config
var constants *confer.Config

func GetProjectRootPath() string {
	path, _ := os.Getwd()
	//parentDir := filepath.Dir(path)
	return path
}

// LoadConfig to load the default configuration
func LoadConfig() error {
	var err error
	configuration = confer.NewConfig()
	Environment = os.Getenv("GO_ENV")
	configuration.SetRootPath(GetProjectRootPath())
	err = configuration.ReadPaths("sharedUtilities/config/application.config.yaml")
	return err
}

// LoadSecrets to load the project constants
func LoadSecrets() error {
	var err error
	secrets = confer.NewConfig()
	Environment = os.Getenv("GO_ENV")
	secrets.SetRootPath(GetProjectRootPath())
	err = secrets.ReadPaths("sharedUtilities/config/secrets.yaml")
	return err
}

// LoadConstants to load the project constants
func LoadConstants() error {
	var err error
	constants = confer.NewConfig()
	Environment = os.Getenv("GO_ENV")
	constants.SetRootPath(GetProjectRootPath())
	err = constants.ReadPaths("sharedUtilities/config/constants.yaml")
	return err
}

// GetString function to get string value of key
func GetString(key string) string {
	defer PanicHandler(true, false, "Panic Enountered in GetString function")
	if IsKeyExistsInConfig(Environment + "." + key) {
		return configuration.GetString(Environment + "." + key)
	} else if IsKeyExistsInConfig(key) {
		return configuration.GetString(key)
	} else {
		return ""
	}
}

// IsKeyExistsInConfig function to check if key exists or not
func IsKeyExistsInConfig(key string) bool {
	defer PanicHandler(true, false, "Panic Enountered in IsKeyExistsInConfig function")
	return configuration.IsSet(key)
}

// GetSecret function to get string value of secret key
func GetSecret(key string) string {
	defer PanicHandler(true, false, "Panic Enountered in GetSecret function")
	if IsKeyExistsSecrets(Environment + "." + key) {
		return secrets.GetString(Environment + "." + key)
	} else if IsKeyExistsSecrets(key) {
		return secrets.GetString(key)
	} else {
		return ""
	}
}

// IsKeyExistsSecrets function to check if key exists or not
func IsKeyExistsSecrets(key string) bool {
	defer PanicHandler(true, false, "Panic Enountered in IsKeyExistsSecrets function")
	return secrets.IsSet(key)
}

// IsKeyExistsInConstants function to check if key exists or not
func IsKeyExistsInConstants(key string) bool {
	defer PanicHandler(true, false, "Panic Enountered in IsKeyExistsInConstants function")
	return constants.IsSet(key)
}

// GetInt function to get integer value of key
func GetInt(key string) int {
	defer PanicHandler(true, false, "Panic Enountered in GetInt function")
	if IsKeyExistsInConfig(Environment + "." + key) {
		return configuration.GetInt(Environment + "." + key)
	} else if IsKeyExistsInConfig(key) {
		return configuration.GetInt(key)
	} else {
		return 0
	}
}

// GetIntConstant function to get integer value of constant key
func GetIntConstant(key string) int {
	defer PanicHandler(true, false, "Panic Enountered in GetIntConstant function")
	if IsKeyExistsInConstants(Environment + "." + key) {
		return constants.GetInt(Environment + "." + key)
	} else if IsKeyExistsInConstants(key) {
		return constants.GetInt(key)
	} else {
		return 0
	}
}

// GetStringConstant function to get string value of constant key
func GetStringConstant(key string) string {
	defer PanicHandler(true, false, "Panic Enountered in GetStringConstant function")
	if IsKeyExistsInConstants(Environment + "." + key) {
		return constants.GetString(Environment + "." + key)
	} else if IsKeyExistsInConstants(key) {
		return constants.GetString(key)
	} else {
		return ""
	}
}

// GetApiHitUrl function for fetching api-hit url
func GetApiHitUrl(apiDomain string, apiRoute string) string {
	defer PanicHandler(true, false, "Panic Enountered in GetApiHitUrl function")
	apiDomainString := GetString("apis." + apiDomain + ".domain")
	apiPath := GetString("apis." + apiDomain + "." + apiRoute)
	apiHitUrl := apiDomainString + apiPath
	return apiHitUrl
}

// Setter function to set Constant keys
func SetConstant(key string, value interface{}) {
	defer PanicHandler(true, false, "Panic Enountered in SetConstant function")
	constants.Set(Environment+"."+key, value)
}

// Setter function to set Secrets Keys
func SetSecret(key string, value interface{}) {
	defer PanicHandler(true, false, "Panic Enountered in SetSecret function")
	secrets.Set(Environment+"."+key, value)
}

func ExtServiceUrl(serviceDomain string, serviceName string) string {
	defer PanicHandler(true, false, "Panic Enountered in ExtServiceUrl function")
	apiDomainString := GetString("apis." + serviceDomain + ".domain")
	apiPath := GetString("apis." + serviceDomain + "." + serviceName + ".service")
	apiHitUrl := apiDomainString + apiPath
	return apiHitUrl
}
