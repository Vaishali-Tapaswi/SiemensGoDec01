package storage

import (
	"fmt"
	"httpdemo/types"
)

type EmpDao struct {
	Constr string
}

func (dao types.EmpDao) Read() []types.Emp {
	db := getconnection(dao.Constr)
	defer db.Close()
	rows, err := db.Query("SELECT empno, ename, salary FROM emptable ")
	if err != nil {
		return nil
	}
	defer rows.Close()

	emps := make([]types.Emp, 0)
	for rows.Next() {
		var e types.Emp
		if err := rows.Scan(&e.Empno, &e.Ename, &e.Salary); err != nil {
			return nil
		}
		emps = append(emps, e)
	}
	if err := rows.Err(); err != nil {
		return nil
	}
	return emps
}

func (dao EmpDao) Insert(e types.Emp) error {
	fmt.Println("insert with ", e)
	db := getconnection(dao.Constr)
	fmt.Println("after db", db)
	result, err := db.Exec("insert into emptable values($1, $2, $3)", e.Empno, e.Ename, e.Salary)
	fmt.Println("Insert result", result, "err ", err)
	return err
}

/*
func (dao EmpDao) Delete(db *sql.DB, empno int) int {
	result, err := db.Exec("delete from emptable where empno = $1)", empno)
	if err != nil {
		return 0
	}
	fmt.Println("Delete result", result, "err ", err)
	rowsaff, err := result.RowsAffected()
	return int(rowsaff)
}

func (dao EmpDao) Update(db *sql.DB, e Emp) error {
	result, err := db.Exec("update  emptable set ename=$1, salary=$2 where empno=$3", e.Ename, e.Salary, e.Empno)
	fmt.Println("Update result", result, "err ", err)
	return err
}

func (dao EmpDao) Read(db *sql.DB) []Emp {
	rows, err := db.Query("SELECT empno, ename, salary FROM emptable ")
	if err != nil {
		return nil
	}
	defer rows.Close()

	emps := make([]Emp, 0)
	for rows.Next() {
		var e Emp
		if err := rows.Scan(&e.Empno, &e.Ename, &e.Salary); err != nil {
			return nil
		}
		emps = append(emps, e)
	}
	if err := rows.Err(); err != nil {
		return nil
	}
	return emps
}
*/
