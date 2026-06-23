package envdiff

import (
	"fmt"
	"strings"
)

type Env map[string]string

func Parse(content string) (Env, error) {
	env :=Env{}
	lines := strings.Split(content, "\n")

	for lineNum,line := range lines{
		line = strings.TrimSpace(line)

		if line == "" || strings.HasPrefix(line, "#"){
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2{
			return nil, fmt.Errorf("invalid line %d: %s", lineNum+1, line)
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		if key == ""{
			return nil, fmt.Errorf("invalid line %d: key is empty", lineNum+1)
		}
		if _, exists := env[key]; exists{
			return nil, fmt.Errorf("invalid line %d: duplicate key %s", lineNum+1, key)
		}

		value = strings.Trim(value, `"'`)
		env[key] = value
	}
	return env, nil
}