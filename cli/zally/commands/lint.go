package commands

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/urfave/cli"
	"github.com/zalando/zally/cli/zally/domain"
	"github.com/zalando/zally/cli/zally/utils"
	"github.com/zalando/zally/cli/zally/utils/formatters"
)

// LintCommand lints given API definition file
var LintCommand = cli.Command{
	Name:      "lint",
	Usage:     "Lint given `FILE` with API definition",
	Action:    lint,
	ArgsUsage: "FILE",
}

func lint(c *cli.Context) error {
	jsonOutput := c.GlobalString("format") == "json"
	if !c.Args().Present() {
		if !jsonOutput {
			cli.ShowCommandHelp(c, c.Command.Name)
		}
		return domain.NewAppError(fmt.Errorf("Please specify Swagger File"),
			domain.ClientError)
	}

	var formatter formatters.Formatter
	if !jsonOutput {
		var err error
		formatter, err = formatters.NewFormatter(c.GlobalString("format"))
		if err != nil {
			cli.ShowCommandHelp(c, c.Command.Name)
			return domain.NewAppError(err, domain.ClientError)
		}
	}

	path := c.Args().First()
	data, err := readFile(path)
	if err != nil {
		return domain.NewAppError(err, domain.ClientError)
	}
	skipSslVerification := c.Bool("skip-ssl-verification")
	requestBuilder := utils.NewRequestBuilder(
		c.GlobalString("linter-service"), c.GlobalString("token"), c.App)
	violations, raw, err := doRequest(requestBuilder, data, skipSslVerification)
	if err != nil {
		return domain.NewAppError(err, domain.ServerError)
	}

	if jsonOutput {
		if _, err := c.App.Writer.Write(raw); err != nil {
			return domain.NewAppError(err, domain.ClientError)
		}
	} else {
		var buffer bytes.Buffer
		resultPrinter := utils.NewResultPrinter(&buffer, formatter)
		resultPrinter.PrintViolations(violations)
		fmt.Fprint(c.App.Writer, buffer.String())
	}

	numberOfMustViolations := len(violations.Must())
	if numberOfMustViolations > 0 {
		message := fmt.Sprintf("Failing because: %d 'MUST' violation(s) found", numberOfMustViolations)
		if !jsonOutput {
			message = formatter.FormatErrorMessage(message)
		}
		return domain.NewAppError(errors.New(message), domain.ValidationError)
	}

	return nil
}

func readFile(path string) (string, error) {
	var contents []byte
	var err error

	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		contents, err = readRemoteFile(path)
	} else {
		contents, err = readLocalFile(path)
	}

	if err != nil {
		return "", err
	}

	return string(contents), nil
}

func readLocalFile(path string) ([]byte, error) {
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	return ioutil.ReadFile(absolutePath)
}

func readRemoteFile(url string) ([]byte, error) {
	response, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer response.Body.Close()
	return ioutil.ReadAll(response.Body)
}

func doRequest(requestBuilder *utils.RequestBuilder, data string, skipSslVerification bool) (*domain.Violations, []byte, error) {
	var apiViolationsRequest domain.APIViolationsRequest
	apiViolationsRequest.APIDefinitionString = data
	requestBody, err := json.MarshalIndent(apiViolationsRequest, "", "  ")
	if err != nil {
		return nil, nil, err
	}

	request, err := requestBuilder.Build("POST", "/api-violations", bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, nil, err
	}

	response, err := utils.DoHTTPRequest(request, skipSslVerification)
	if err != nil {
		return nil, nil, err
	}

	var violations domain.Violations
	raw, err := readJSONResponse(response, &violations)
	if err != nil {
		return nil, nil, err
	}
	return &violations, raw, nil
}
