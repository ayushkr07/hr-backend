package onboardingservice

func OnboardingSubmit(c *gin.Context, inputParams map[string]any, logs *utils.MerpGoLogs, apmTxn *apm.Transaction, apmCtx context.Context, status int) (int, any) {
	defer utils.PanicHandler(true, false, "Panic occurred in OnboardingSubmit service")

	service := apmTxn.StartSpan("service", "service", nil)
	defer service.End()

	if status != http.StatusOK {
		return errorResponse(logs, "Token Expired", http.StatusUnauthorized)
	}

	// Extract form data
	inputParams["mobile"] = c.PostForm("mobile")
	inputParams["pan"] = c.PostForm("pan")
	inputParams["tenth_percentage"] = c.PostForm("tenth_percentage")
	inputParams["twelfth_percentage"] = c.PostForm("twelfth_percentage")
	inputParams["has_experience"] = c.PostForm("has_experience")
	inputParams["organization"] = c.PostForm("organization")
	inputParams["total_experience"] = c.PostForm("total_experience")
	inputParams["current_salary"] = c.PostForm("current_salary")
	inputParams["expected_salary"] = c.PostForm("expected_salary")

	// Extract uploaded files
	resumeFile, _ := c.FormFile("resume")
	marksheet10File, _ := c.FormFile("marksheet_10th")
	marksheet12File, _ := c.FormFile("marksheet_12th")

	files := map[string]*multipart.FileHeader{
		"resume":         resumeFile,
		"marksheet_10th": marksheet10File,
		"marksheet_12th": marksheet12File,
	}

	// Validate all inputs
	if err := validateOnboardingSubmitParams(inputParams, files); err != nil {
		return errorResponse(logs, err.Error(), http.StatusBadRequest)
	}

	// Experience mapping
	hasExp := strings.ToLower(utils.InterfaceToString(inputParams["has_experience"])) == "true"
	var workExp map[string]any
	if hasExp {
		workExp = map[string]any{
			"organization":     inputParams["organization"],
			"total_experience": inputParams["total_experience"],
			"current_salary":   inputParams["current_salary"],
			"expected_salary":  inputParams["expected_salary"],
		}
	}

	// Read files
	resumeBytes, _ := readFile(resumeFile)
	marks10Bytes, _ := readFile(marksheet10File)
	marks12Bytes, _ := readFile(marksheet12File)

	// DB insert
	queryResponse, insertErr := emphrconnectmodel.InsertAreaManagerData(
		inputParams, files, workExp, resumeBytes, marks10Bytes, marks12Bytes, apmTxn, apmCtx, logs,
	)
	if insertErr != nil {
		utils.SendErrAlerts(insertErr, "Error while inserting Area Manager data")
		return errorResponse(logs, "Insert Error: "+insertErr.Error(), http.StatusInternalServerError)
	}

	output := map[string]any{
		"status":  http.StatusOK,
		"data":    []map[string]int64{queryResponse},
		"message": "success",
	}

	respStr, _ := json.Marshal(queryResponse)
	logs.Data = string(respStr)
	logs.Code = http.StatusOK
	logs.Message = "success"

	return http.StatusOK, output
}

func validateOnboardingSubmitParams(inputs map[string]any, files map[string]*multipart.FileHeader) error {
	requiredFields := []string{"mobile", "pan", "tenth_percentage", "twelfth_percentage"}
	for _, f := range requiredFields {
		if strings.TrimSpace(utils.InterfaceToString(inputs[f])) == "" {
			return errors.New("Missing mandatory field: " + f)
		}
	}

	if !validateMobile(utils.InterfaceToString(inputs["mobile"])) {
		return errors.New("Invalid mobile number")
	}
	if len(utils.InterfaceToString(inputs["pan"])) != 10 {
		return errors.New("Invalid PAN")
	}

	fileKeys := []string{"resume", "marksheet_10th", "marksheet_12th"}
	for _, key := range fileKeys {
		if files[key] == nil {
			return errors.New("Missing file: " + key)
		}
		if err := validateFile(files[key]); err != nil {
			return err
		}
	}

	hasExp := strings.ToLower(utils.InterfaceToString(inputs["has_experience"])) == "true"
	if hasExp {
		expFields := []string{"organization", "total_experience", "current_salary", "expected_salary"}
		for _, f := range expFields {
			if strings.TrimSpace(utils.InterfaceToString(inputs[f])) == "" {
				return errors.New("Missing experience detail: " + f)
			}
		}
	}

	return nil
}
