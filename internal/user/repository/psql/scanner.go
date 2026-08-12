package psql

type Scanner interface {
	Scan(dest ...any) error
}
