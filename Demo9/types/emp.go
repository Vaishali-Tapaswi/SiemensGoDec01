package types

import(
	"fmt"
	"encoding/json"
)

type Emp struct {
	Empno  int     `json:"empno"`
	Ename  string  `json:"empname"`
	Salary float64 `json:"sal"`
}
func (emp Emp) Tojson() string {
	b, err := json.Marshal(emp)
	if err != nil {
		fmt.Println("error in converting to json:", err)
	}
	return string(b)
}

func FromEmpjson(str string) (Emp,  error) {
	var emp Emp
	err:= json.Unmarshal([]byte(str), &emp)
	return emp, err
}
func FromEmpSlicejson(str string) ([]Emp,  error) {
	var emps []Emp
	err:= json.Unmarshal([]byte(str), &emps)
	return emps, err
}


