package config

import (
	"fmt"
	"hr-backend/sharedUtilities/lib/utils"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
)

func LoadConfigurations() {

	err := godotenv.Load(filepath.Join(utils.GetProjectRootPath(), ".env"))
	env := os.Getenv("GO_ENV")
	if err != nil {
		fmt.Println("Could not load the environment configuration because of following err " + err.Error() + " ...!!!")
		os.Exit(1)
	} else {
		log.Println("Successfully loaded environment variables for : ", env)
	}
	err = utils.LoadConfig()
	if err != nil {
		fmt.Println("Could not load the configuration because of following err " + err.Error() + " ...!!!")
		msg := "Could not load the " + env + " configuration"
		utils.FailOnError(err, msg)
		os.Exit(1)
	} else {
		fmt.Println("Configuration sucessfully loaded for environment " + env + " ...!!!")
	}
	err = utils.LoadSecrets()
	if err != nil {
		fmt.Println("Could not load the secrets because of following err " + err.Error() + " ...!!!")
		msg := "Could not load the " + env + " secrets"
		utils.FailOnError(err, msg)
		os.Exit(1)
	} else {
		fmt.Println("Secrets sucessfully loaded for environment " + env + " ...!!!")
	}
	err = utils.LoadConstants()
	if err != nil {
		fmt.Println("Could not load the constants because of following err " + err.Error() + " ...!!!")
		msg := "Could not load the " + env + " constants"
		utils.FailOnError(err, msg)
		os.Exit(1)
	} else {
		fmt.Println("Constants sucessfully loaded for environment " + env + " ...!!!")
	}

	startTime := time.Now()
	validationRegistrationErr := utils.SetupValidator()
	endTime := time.Now()
	if validationRegistrationErr != nil {
		fmt.Println("Central validator setup and registration failed !! Error : ", validationRegistrationErr)
		utils.SendErrAlerts(validationRegistrationErr, "Error in setting up central validator")
		os.Exit(1)
	} else {
		fmt.Println("Central validator setup and custom regex registration successful.")
	}
	fmt.Printf("Time taken for custom regex validation : %d micro-seconds\n\n", endTime.Sub(startTime).Microseconds())
}
