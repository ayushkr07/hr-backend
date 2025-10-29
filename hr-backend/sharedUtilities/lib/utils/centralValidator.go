package utils

import (
	"regexp"

	"github.com/go-playground/validator"
)

var Validator *validator.Validate

// Custom Regex map, these maps are registered to central validator on start of server.
// Please Note :- the custom regex should always start with "im_" to prevent conflicts with the regexes provided by the validator library
var CustomRegexMap = map[string]string{
	"im_date12hrAmPm": `^(0[1-9]|[12]\d|3[01])-(0[1-9]|1[0-2])-\d{4} (0[1-9]|1[0-2]):[0-5]\d:[0-5]\d (AM|PM)$`,
	// regex for date of format dd-mm-yyyy hh:mi:ss AM/PM ; here time is in 12 hr format

	"im_url": `^https://.*`, // regex for a url starting with "https://" ; like call recording url in c2c
}

// central validation function, input should be a struct.
func CentralValidator(inputStruct interface{}, completeErr bool) ValidationResponse {
	var resp ValidationResponse
	defer PanicHandler(true, false, "Panic encountered in Central Validator.")

	validationErr := Validator.Struct(inputStruct) // Validate the struct

	Errfield, ErrTag := "", ""
	if validationErr != nil {
		if completeErr {
			invalidFields := make(map[string]string)
			for _, individualErr := range validationErr.(validator.ValidationErrors) {
				Errfield = individualErr.StructField()
				ErrTag = individualErr.Tag()
				invalidFields[Errfield] = ErrTag
			}
			resp.InvalidFields = invalidFields
			resp.Message = "required missing / invalid inputs found"
		} else {
			for _, individualErr := range validationErr.(validator.ValidationErrors) {
				Errfield = individualErr.StructField()
				ErrTag = individualErr.Tag()
				break
			}

			if ErrTag == "required" {
				resp.Message = "Mandatory params missing : " + Errfield
			} else {
				resp.Message = "Invalid input for : " + Errfield
			}
		}
	} else {
		resp.Validity = true
	}

	return resp
}

// function to setup new validator and register the regexes mentv1.GET("/v1/fetch-hr-spoc", employeeSeparation.GetHrSpocDetails)ioned in CustomRegexMap at start of the server
func SetupValidator() error {
	Validator = validator.New()
	var registrationErr error

	for tag, pattern := range CustomRegexMap {
		compiledRegex := regexp.MustCompile(pattern)

		err := Validator.RegisterValidation(tag, func(fl validator.FieldLevel) bool {
			return compiledRegex.MatchString(fl.Field().String())
		})
		if err != nil {
			registrationErr = err
			break
		}
	}

	return registrationErr
}