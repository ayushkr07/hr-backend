package stshistory

import (
	"hr-backend/sharedUtilities/lib/database"
	"hr-backend/sharedUtilities/lib/utils"

	"github.com/newrelic/go-agent/v3/newrelic"
)

func UpdateStsHistory(inputParams map[string]interface{}, txn *newrelic.Transaction, logs *utils.MerpGoLogs) (map[string]int, error) {
	utils.PanicHandler(true, false, "Panic occurred in UpdateStsHistory")

	mainConn, connErr := database.GetDatabaseConnection("main")
	if connErr != nil {
		utils.SendErrAlerts(connErr, "Main PostGres DB Connection error in UpdateStsHistory func")
		return nil, connErr
	}

	stsCompid, _ := inputParams["sts_companyid"].(string)
	comments, _ := inputParams["comments"].(string)
	mailFrom, _ := inputParams["mail_from"].(string)
	mailFromName, _ := inputParams["mail_from_name"].(string)
	employeeArr, _ := inputParams["employeeArr"].(string)
	updatedBy, _ := inputParams["updated_by"].(string)
	glid, _ := inputParams["glid"].(string)
	moduleName, _ := inputParams["module_name"].(string)
	ccflagStr, _ := inputParams["ccflag"].(string)
	ccflag := utils.StringToInteger(ccflagStr)
	subject, _ := inputParams["subject"].(string)
	if subject == "" {
		subject = "sts history updated for" + stsCompid
	}
	sourceFns := 15
	stsmailFlag := 0
	updateFlag := 1
	companyid := 0

	procSql := `BEGIN SP_UPDATE_STS_HIST(:MY_COMPANY_ID, :MY_COMMENTS, :MY_MAILFROM, :MY_MAILFROMNAME, :MY_ADDITIONALCC, :MY_UPDATEDBY, :MY_MODULE_NAME, :MY_FLAG_CC, :IN_MY_SUBJECT, :IN_IDISCOMPID, :IN_SOURCE_FNS_ID ,:IN_STS_MAIL_FLAG,:IN_STS_UPDATE_FLAG,:IN_FK_GLUSR_ID); END;`
	var params = make(map[string]interface{}, 0)
	params["MY_COMPANY_ID"] = stsCompid
	params["MY_COMMENTS"] = comments
	params["MY_MAILFROM"] = mailFrom
	params["MY_MAILFROMNAME"] = mailFromName
	params["MY_ADDITIONALCC"] = employeeArr
	params["MY_UPDATEDBY"] = updatedBy
	params["MY_MODULE_NAME"] = moduleName
	params["MY_FLAG_CC"] = ccflag
	params["IN_MY_SUBJECT"] = subject
	params["IN_IDISCOMPID"] = companyid
	params["IN_SOURCE_FNS_ID"] = sourceFns
	params["IN_STS_MAIL_FLAG"] = stsmailFlag
	params["IN_STS_UPDATE_FLAG"] = updateFlag
	params["IN_FK_GLUSR_ID"] = glid

	newRelicData := make(map[string]interface{}, 0)
	newRelicData["dbname"] = "main"
	newRelicData["operation"] = "UPDATE"
	newRelicData["collection"] = "SP_UPDATE_STS_HIST Proc"
	newRelicData["segment"] = "Oracle SQL - UpdateStsHistory"

	_, execErr := database.ExecProcOracle(mainConn, procSql, params, nil, 2, newRelicData, txn)
	if execErr != nil {
		utils.SendErrAlerts(execErr, "PostGres query execution error in UpdateStsHistory func")
		return nil, execErr
	}
	return map[string]int{"sts_hist_updated": 1}, nil
}
