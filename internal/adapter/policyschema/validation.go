package policyschema

import (
	"fmt"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/common/types"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/message"
)

// Tetragon v1.8.0 ships CEL constraints in the CRD's JSON schema.
// Compile only those embedded rules. The operator's policy is the data.
const validationKeyword = "x-kubernetes-validations"

type validationRule struct {
	program cel.Program
	message string
}

type validationRules []validationRule
type validationFailure string

func (validationFailure) KeywordPath() []string                     { return []string{validationKeyword} }
func (e validationFailure) LocalizedString(*message.Printer) string { return string(e) }

func (rules validationRules) Validate(ctx *jsonschema.ValidatorContext, value any) {
	for _, rule := range rules {
		result, _, err := rule.program.Eval(map[string]any{"self": value})
		if err != nil || result != types.True {
			ctx.AddError(validationFailure(rule.message))
		}
	}
}

func schemaVocabulary() *jsonschema.Vocabulary {
	env, err := cel.NewEnv(cel.Variable("self", cel.DynType))
	if err != nil {
		panic(err)
	}
	return &jsonschema.Vocabulary{
		URL: "https://kubernetes.io/x-kubernetes-validations",
		Compile: func(_ *jsonschema.CompilerContext, node map[string]any) (jsonschema.SchemaExt, error) {
			raw, ok := node[validationKeyword]
			if !ok {
				return nil, nil
			}
			var rules validationRules
			for _, r := range array(raw) {
				entry := object(r)
				ast, issues := env.Compile(word(entry["rule"]))
				if issues.Err() != nil {
					return nil, fmt.Errorf("compile Tetragon's validation rule: %w", issues.Err())
				}
				program, err := env.Program(ast)
				if err != nil {
					return nil, err
				}
				rules = append(rules, validationRule{program: program, message: word(entry["message"])})
			}
			return rules, nil
		},
	}
}
