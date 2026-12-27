package commands

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/urfave/cli"
	"github.com/zalando/zally/cli/zally/domain"
	"github.com/zalando/zally/cli/zally/utils"
	"github.com/zalando/zally/cli/zally/utils/formatters"
)

// SupportedRulesCommand lists supported rules
var SupportedRulesCommand = cli.Command{
	Name:   "rules",
	Usage:  "List supported rules",
	Action: listRules,
	Flags: []cli.Flag{
		cli.StringFlag{
			Name:  "type",
			Usage: "Rules Type",
		},
	},
}

var supportedTypes = []string{}

func listRules(c *cli.Context) error {
	ruleType := strings.ToLower(c.String("type"))
	err := validateType(ruleType)
	if err != nil {
		return domain.NewAppError(err, domain.ClientError)
	}

	jsonOutput := c.GlobalString("format") == "json"
	var formatter formatters.Formatter
	if !jsonOutput {
		formatter, err = formatters.NewFormatter(c.GlobalString("format"))
		if err != nil {
			cli.ShowCommandHelp(c, c.Command.Name)
			return domain.NewAppError(err, domain.ClientError)
		}
	}

	requestBuilder := utils.NewRequestBuilder(
		c.GlobalString("linter-service"), c.GlobalString("token"), c.App)
	rules, raw, err := fetchRules(requestBuilder, ruleType, c.Bool("skip-ssl-verification"))
	if err != nil {
		return domain.NewAppError(err, domain.ServerError)
	}

	if jsonOutput {
		if _, err := c.App.Writer.Write(raw); err != nil {
			return domain.NewAppError(err, domain.ClientError)
		}
	} else {
		printRules(c.App.Writer, rules, formatter)
	}

	return nil
}

func validateType(ruleType string) error {
	switch ruleType {
	case
		"must",
		"should",
		"may",
		"hint",
		"":
		return nil
	}
	return fmt.Errorf("%s is not supported", ruleType)
}

func fetchRules(requestBuilder *utils.RequestBuilder, rulesType string, skipSslVerification bool) (*domain.Rules, []byte, error) {
	uri := "/supported-rules?is_active=true"
	if rulesType != "" {
		uri += "&type=" + rulesType
	}
	request, err := requestBuilder.Build("GET", uri, nil)
	if err != nil {
		return nil, nil, err
	}

	response, err := utils.DoHTTPRequest(request, skipSslVerification)
	if err != nil {
		return nil, nil, err
	}

	var rules domain.Rules
	raw, err := readJSONResponse(response, &rules)
	if err != nil {
		return nil, nil, err
	}
	return &rules, raw, nil
}

func printRules(writer io.Writer, rules *domain.Rules, formatter formatters.Formatter) {
	var buffer bytes.Buffer

	resultPrinter := utils.NewResultPrinter(&buffer, formatter)
	resultPrinter.PrintRules(rules)

	fmt.Fprint(writer, buffer.String())
}
