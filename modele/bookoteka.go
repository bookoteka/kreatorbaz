package modele

import "database/sql"

type KsiazkaBookoteka struct {
	ID            int
	Autor         string
	Tytul         string
	FormatKsiazki string
	Jednotomowka  bool
	NazwaSerii    sql.NullString
	Ocena         string
	PrzeczytanoW  string
	Strony        int
}
