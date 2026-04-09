package obrabotchik

import (
	"strconv"
	"strings"
	"task1/pkg/utils"
)

func HandleCommands(tokens []string) []string {
	var res []string

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		if strings.HasPrefix(token, "(") && strings.HasSuffix(token, ")") {

			cmd, n := ParseCommand(token)

			if n > len(res) {
				n = len(res)
			}

			for j := 0; j < n; j++ {
				idx := len(res) - 1 - j

				switch cmd {
				case "up":
					res[idx] = strings.ToUpper(res[idx])
				case "low":
					res[idx] = strings.ToLower(res[idx])
				case "cap":
					res[idx] = utils.Capitalize(res[idx])
				case "hex":
					res[idx] = ConvertBase(res[idx], 16)
				case "bin":
					res[idx] = ConvertBase(res[idx], 2)
				}
			}
			continue
		}
		res = append(res, token)
	}
	return res
}

func ParseCommand(token string) (cmd string, n int) {
	token = strings.Trim(token, "()")
	parts := strings.Split(token, ",")
	cmd = strings.TrimSpace(parts[0])

	if len(parts) == 1 {
		return cmd, 1
	}

	numStr := strings.TrimSpace(parts[1])
	num, err := strconv.Atoi(numStr)
	if err != nil {
		return cmd, 1
	}

	return cmd, num
}
