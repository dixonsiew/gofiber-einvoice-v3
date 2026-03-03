package model

import dbm "einvoice/dbmodel"

type Document struct {
	Format       string `json:"format"`
	Document     string `json:"document"`
	DocumentHash string `json:"documentHash"`
	CodeNumber   string `json:"codeNumber"`
}

type EventRp struct {
	Setting dbm.INTF_INT_EINVOICE_SETTING     `json:"Setting"`
	Event   dbm.INTF_INT_EINVOICE_EVENTS      `json:"Event"`
	Buyer   dbm.INTF_INT_EINVOICE_BUYER       `json:"Buyer"`
	Supp    dbm.INTF_INT_EINVOICE_SUPPLIER    `json:"Supp"`
	Items   []dbm.INTF_INT_EINVOICE_LINE_ITEM `json:"Items"`
}

type CancelDocDto struct {
	Reason string `json:"reason" validate:"required,min=1"`
}

type Setting struct {
	DB_URL        string
	DB_PORT       string
	DB_SERVER     string
	DB_SERVICE    string
	DB_USER       string
	DB_PASSWORD   string
	PORT          string
	BASE_URL      string
	API_BASE_URL  string
	CLIENT_ID     string
	CLIENT_SECRET string
	CERT_NAME     string
	CERT_PASS     string
	DOC_VER       string
}
