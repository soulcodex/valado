package util

type Thing struct{}

func (Thing) Method() string { return "method" }

func Allowed() string { return "allowed" }

func Other() string { return "other" }

var Value = 1

const Constant = 2
