package modele

import "database/sql"

type KsiazkaBlue struct {
	ID            int
	Tytul         string
	Autor         string
	Strony        int
	PrzeczytanoW  string
	FormatKsiazki string
	NazwaSerii    sql.NullString
	Jednotomowka  bool
	Ocena         int
	Jezyk         string
	Notatki       sql.NullString
}

type FanfikBlue struct {
	ID                int
	Tytul             string
	Autor             string
	LiczbaSlow        int
	Ocena             int
	PoziomPikantnosci string
	Miesiac           int
	Rok               int
	Link              string
	Strony            int
}
