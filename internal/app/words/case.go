package words

import "fmt"

func CaseID(id int) string { return fmt.Sprintf("%04d", id) }
func CaseTo(id int) string { return "/decisions/" + CaseID(id) }
