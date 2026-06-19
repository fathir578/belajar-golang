package main

type Ksatria struct {
	Nama string
	HP   int
}

type Senjata struct {
	Nama       string
	DayaSerang int
}

type Monster struct {
	HP         int
	DayaSerang int
}

const (
	MonsterHP        = 100
	MonsterAttack    = 20
	DefaultKsatriaHP = 100
)
