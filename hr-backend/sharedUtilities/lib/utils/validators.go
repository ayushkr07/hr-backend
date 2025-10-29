package utils

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	jwt "github.com/gbrlsnchs/jwt/v3"
	"github.com/gin-gonic/gin"
)

// AuthTokenPayload structure to capture the decoded payload structure
type AuthTokenPayload struct {
	jwt.Payload
	Aud string `json:"aud"`
}

// ValidateAuthToken function to validate the auth token
func ValidateAuthToken(token string, subject string, audience string, validate chan bool) {
	defer PanicHandler(true, false, "Panic Error encountered in ValidateAuthToken")
	// hash-secret-key
	jwtsaltkkey := GetSecret("jwt.saltkey")
	var hashSecretKey = jwt.NewHS256([]byte(jwtsaltkkey))
	// token from string to bytes
	authToken := []byte(token)
	var (
		now = time.Now()

		// Validate claims "iat", "exp" and "aud".
		iatValidator = jwt.IssuedAtValidator(now)
		expValidator = jwt.ExpirationTimeValidator(now)
		issValidator = jwt.IssuerValidator(audience)
		subValidator = jwt.SubjectValidator(subject)

		// Use jwt.ValidatePayload to build a jwt.VerifyOption.
		// Validators are run in the order informed.
		payLoad         AuthTokenPayload
		validatePayload = jwt.ValidatePayload(&payLoad.Payload, iatValidator, expValidator, issValidator, subValidator)
	)
	_, err := jwt.Verify(authToken, hashSecretKey, &payLoad, validatePayload)
	if err != nil {
		fmt.Println("Validation error!" + err.Error())
		validate <- false
	} else {
		validate <- true
	}
}

func AuthenticateRequest(inputParams map[string]interface{}, authType string, c *gin.Context) int {
	defer PanicHandler(true, false, "Panic Error encountered in AuthenticateRequest")
	response := 0
	switch authType {
	case "employee":
		jwtValidatorChan := make(chan bool)
		AK, _ := Isset(inputParams, "AK", "")
		empid, _ := Isset(inputParams, "empid", "")

		go ValidateAuthToken(AK, empid, "EMPLOYEE", jwtValidatorChan)
		if <-jwtValidatorChan {
			response = http.StatusOK
		} else {
			response = http.StatusUnauthorized
		}
	case "ip":
		ipValidatorChan := make(chan bool)
		requestIP := c.ClientIP()
		apiRoute := c.FullPath()
		go validateIPWhitelisting(requestIP, apiRoute, ipValidatorChan)
		if <-ipValidatorChan {
			response = http.StatusOK
		} else {
			response = http.StatusUnauthorized
		}
	case "cron":
		cronValidatorChan := make(chan bool)
		AK, _ := Isset(inputParams, "AK", "")

		go ValidateAuthTokenServer(AK, "CRON", cronValidatorChan)
		if <-cronValidatorChan {
			response = http.StatusOK
		} else {
			response = http.StatusUnauthorized
		}
	case "user":
		jwtValidatorChan := make(chan bool)
		AK, _ := Isset(inputParams, "AK", "")
		glid, _ := Isset(inputParams, "glid", "")

		go ValidateAuthToken(AK, glid, "USER", jwtValidatorChan)
		if <-jwtValidatorChan {
			response = http.StatusOK
		} else {
			response = http.StatusUnauthorized
		}
	case "natip":
		if ValidateIPWhitelistingGeneral(c.ClientIP(), "natip") {
			response = http.StatusOK
		} else {
			response = http.StatusUnauthorized
		}
	default:
		response = http.StatusUnauthorized
	}
	return response
}

func ExtractToken(c *gin.Context) string {
	defer PanicHandler(true, false, "Panic Error encountered in ExtractToken")
	var token string
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.AbortWithStatusJSON(401, gin.H{"error": "Authorization header missing"})
		return ""
	} else if !strings.HasPrefix(authHeader, "Bearer ") {
		c.AbortWithStatusJSON(401, gin.H{"error": "Authorization header missing Bearer"})
		return ""
	} else {
		token = strings.Split(authHeader, "Bearer ")[1]
	}
	return token
}

func validateIPWhitelisting(requestIP string, route string, validate chan bool) {
	routeSlice := strings.Split(route, "/")
	routeSlice = routeSlice[2:]
	apiname := strings.Join(routeSlice, "/")
	apiname = "/" + apiname
	whitelistedIpString := GetSecret("ipWhitelisting.api." + apiname)
	ipSlice := strings.Split(whitelistedIpString, ",")
	for _, ip := range ipSlice {
		if ip == requestIP {
			validate <- true
			return
		}
	}
	validate <- false
}

func ValidateIPWhitelistingGeneral(requestIP string, apiname string) bool {
	whitelistedIpString := GetSecret("ipWhitelisting.api." + apiname)
	ipSlice := strings.Split(whitelistedIpString, ",")
	for _, ip := range ipSlice {
		if ip == requestIP {
			return true
		}
	}
	return false
}

func ValidateAuthTokenServer(token string, audience string, validate chan bool) {
	defer PanicHandler(true, false, "Panic Error encountered in ValidateAuthToken")
	// hash-secret-key
	jwtsaltkkey := GetSecret("jwt.saltkey")
	var hashSecretKey = jwt.NewHS256([]byte(jwtsaltkkey))
	// token from string to bytes
	authToken := []byte(token)
	var (
		now = time.Now()

		iatValidator = jwt.IssuedAtValidator(now)
		expValidator = jwt.ExpirationTimeValidator(now)
		issValidator = jwt.IssuerValidator(audience)

		payLoad         AuthTokenPayload
		validatePayload = jwt.ValidatePayload(&payLoad.Payload, iatValidator, expValidator, issValidator)
	)
	_, err := jwt.Verify(authToken, hashSecretKey, &payLoad, validatePayload)
	if err != nil {
		fmt.Println("Validation error!" + err.Error())
		validate <- false
	} else {
		serverIps := GetSecret("ipWhitelisting.serverAkIPs")
		audArray := strings.Split(serverIps, ", ")
		audArray = append(audArray, "10.10.10.144")
		audiences := strings.Split(payLoad.Aud, ",")
		var audFlag bool
		for _, audience := range audiences {
			if Contains(audArray, audience) {
				audFlag = true
				break
			}
		}
		validate <- audFlag
	}
}

func CheckMandatoryParamsExists(inputParams map[string]interface{}, paramslist []string) (bool, string) {
	defer PanicHandler(true, false, "Panic Enountered in CheckMandatoryParams function")

	check := true

	for _, value := range paramslist {
		// Check if value is a string and empty
		if inputParams[value] == "" {
			return false, value
		}
	}

	return check, ""
}

func CheckMandatoryParamsExistsGlobal(inputParams map[string]interface{}, paramslist []string) (bool, string) {
	defer PanicHandler(true, false, "Panic Enountered in CheckMandatoryParamsExistsGlobal function")

	check := true

	for _, value := range paramslist {
		// Check if value is a string and empty
		if inputParams[value] == "" || inputParams[value] == int64(0) {
			return false, value
		}
	}

	return check, ""
}

func ExtractTokenParams(token string, subject string, audience string) map[string]string {
	defer PanicHandler(true, false, "Panic Error encountered in ExtractTokenParams")
	// hash-secret-key
	jwtsaltkkey := GetSecret("jwt.saltkey")
	var hashSecretKey = jwt.NewHS256([]byte(jwtsaltkkey))
	// token from string to bytes
	authToken := []byte(token)
	var (
		now = time.Now()

		// Validate claims "iat", "exp" and "aud".
		iatValidator = jwt.IssuedAtValidator(now)
		expValidator = jwt.ExpirationTimeValidator(now)
		issValidator = jwt.IssuerValidator(audience)
		subValidator = jwt.SubjectValidator(subject)

		// Use jwt.ValidatePayload to build a jwt.VerifyOption.
		// Validators are run in the order informed.
		payLoad         AuthTokenPayload
		validatePayload = jwt.ValidatePayload(&payLoad.Payload, iatValidator, expValidator, issValidator, subValidator)
	)
	_, err := jwt.Verify(authToken, hashSecretKey, &payLoad, validatePayload)
	output := make(map[string]string)
	if err != nil {
		fmt.Println("Validation error!" + err.Error())
		output["status"] = "false"
		output["empid"] = payLoad.Subject
		output["issuer"] = payLoad.Issuer
	} else {
		output["status"] = "true"
	}
	return output
}

func ValidateAuthTokenServerNew(token string, audience string, requestIP string) bool {
	defer PanicHandler(true, false, "Panic Error encountered in ValidateAuthToken")
	// hash-secret-key
	jwtsaltkkey := GetSecret("jwt.saltkey")
	var hashSecretKey = jwt.NewHS256([]byte(jwtsaltkkey))
	// token from string to bytes
	authToken := []byte(token)
	var (
		now = time.Now()

		iatValidator = jwt.IssuedAtValidator(now)
		expValidator = jwt.ExpirationTimeValidator(now)
		issValidator = jwt.IssuerValidator(audience)

		payLoad         AuthTokenPayload
		validatePayload = jwt.ValidatePayload(&payLoad.Payload, iatValidator, expValidator, issValidator)
	)
	_, err := jwt.Verify(authToken, hashSecretKey, &payLoad, validatePayload)
	if err != nil {
		fmt.Println("Validation error!" + err.Error())
		return false
	} else {
		serverIps := GetSecret("ipWhitelisting.serverAkIPs")
		audArray := strings.Split(serverIps, ", ")
		audiences := strings.Split(payLoad.Aud, ",")
		var audFlag bool
		for _, audience := range audiences {
			if audience == "43.205.43.81" && requestIP != "43.205.43.81" {
				return false
			}
			if Contains(audArray, audience) {
				return true
			}
		}
		return audFlag
	}
}

// decodeBase64 decodes a Base64 (URL-encoded) string.
func DecodeBase64(encoded string) ([]byte, error) {
	// JWT uses URL encoding without padding, so we fix padding issues
	if l := len(encoded) % 4; l > 0 {
		encoded += strings.Repeat("=", 4-l)
	}
	return base64.URLEncoding.DecodeString(encoded)
}

func DecodeJWT(tokenString string) map[string]interface{} {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		fmt.Println("Invalid JWT token format")
	}

	// Decode the payload (2nd part of JWT)
	payload, err := DecodeBase64(parts[1])
	if err != nil {
		fmt.Println("Failed to decode JWT payload:" + err.Error())
	}

	// Pretty print the payload
	var prettyPayload map[string]interface{}
	err = json.Unmarshal(payload, &prettyPayload)
	if err != nil {
		fmt.Println("Failed to parse JSON:" + err.Error())
	}
	return prettyPayload
}

func AuthenticateRequestNew(inputParams map[string]interface{}, c *gin.Context) int {
	defer PanicHandler(true, false, "Panic Error encountered in AuthenticateRequestNew")
	AuthToken, _ := Isset(inputParams, "AK", "")
	DecordeValue := DecodeJWT(AuthToken)
	authType := strings.ToLower(DecordeValue["iss"].(string))
	response := 0
	switch authType {
	case "employee":
		jwtValidatorChan := make(chan bool)
		AK, _ := Isset(inputParams, "AK", "")
		empid, _ := Isset(inputParams, "empid", "")

		go ValidateAuthToken(AK, empid, "EMPLOYEE", jwtValidatorChan)
		if <-jwtValidatorChan {
			response = http.StatusOK
		} else {
			response = http.StatusUnauthorized
		}
	case "ip":
		ipValidatorChan := make(chan bool)
		requestIP := c.ClientIP()
		apiRoute := c.FullPath()
		go validateIPWhitelisting(requestIP, apiRoute, ipValidatorChan)
		if <-ipValidatorChan {
			response = http.StatusOK
		} else {
			response = http.StatusUnauthorized
		}
	case "cron":
		cronValidatorChan := make(chan bool)
		AK, _ := Isset(inputParams, "AK", "")

		go ValidateAuthTokenServer(AK, "CRON", cronValidatorChan)
		if <-cronValidatorChan {
			response = http.StatusOK
		} else {
			response = http.StatusUnauthorized
		}
	case "user":
		jwtValidatorChan := make(chan bool)
		AK, _ := Isset(inputParams, "AK", "")
		glid, _ := Isset(inputParams, "glid", "")

		go ValidateAuthToken(AK, glid, "USER", jwtValidatorChan)
		if <-jwtValidatorChan {
			response = http.StatusOK
		} else {
			response = http.StatusUnauthorized
		}
	default:
		response = http.StatusUnauthorized
	}
	return response
}
