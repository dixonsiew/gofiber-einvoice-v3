package service

import (
    "database/sql"
    "einvoice/database"
    "einvoice/dbmodel"
    "einvoice/utils"
    "fmt"
    "slices"
    "strings"

    "github.com/gofiber/fiber/v2"
)

func GetBuyerTin(c *fiber.Ctx, buyer *dbmodel.INTF_INT_EINVOICE_BUYER) {
    tin := ""
    schemes := []string{"NRIC", "BRN", "ARMY"}

    if slices.Contains(schemes, buyer.BUYER_REG_SCHEME_ID) {
        tin = GetTin(buyer.BUYER_REG_ID)
        if tin == "" {
            tin = utils.GetBuyerTin(buyer.BUYER_REG_ID, buyer.BUYER_REG_SCHEME_ID, c)
            if tin != "" {
                buyer.BUYER_TIN = tin
                InsertTin(tin, buyer.BUYER_REG_ID)
            }
        } else {
            buyer.BUYER_TIN = tin
        }
    }
}

func InsertTin(tin string, nric string) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `INSERT INTO INTF_INT_EINVOICE_NRIC_MAPPING (NRIC, TIN) VALUES(:1, :2)`
    _, err := db.Exec(q, nric, tin)
    if err != nil {
        utils.LogError(err)
    }
}

func GetTin(nric string) string {
    tin := ""
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return tin
    }

    q := `SELECT TIN FROM INTF_INT_EINVOICE_NRIC_MAPPING WHERE NRIC = :nric FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q, nric)
    if err != nil {
        utils.LogError(err)
        return tin
    }

    defer rows.Close()

    var TIN sql.NullString

    if rows.Next() {
        err := rows.Scan(&TIN)

        if err != nil {
            utils.LogError(err)
            return tin
        }

        tin = TIN.String
    }

    return tin
}

func GetInvoiceSetting() (dbmodel.INTF_INT_EINVOICE_SETTING, error) {
    o := dbmodel.INTF_INT_EINVOICE_SETTING{}
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EINVOICE_VERSION, CURRENCY_CODE, CURRENCY_EXCHANGE_RATE, BILLING_FREQUENCY, TAX_TYPE 
        FROM INTF_INT_EINVOICE_SETTING 
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    var (
        EINVOICE_VERSION       sql.NullString
        CURRENCY_CODE          sql.NullString
        CURRENCY_EXCHANGE_RATE sql.NullString
        BILLING_FREQUENCY      sql.NullString
        TAX_TYPE               sql.NullString
    )

    if rows.Next() {
        err := rows.Scan(&EINVOICE_VERSION, &CURRENCY_CODE, &CURRENCY_EXCHANGE_RATE, &BILLING_FREQUENCY, &TAX_TYPE)

        if err != nil {
            utils.LogError(err)
            return o, err
        }

        o.EINVOICE_VERSION = EINVOICE_VERSION.String
        o.CURRENCY_CODE = CURRENCY_CODE.String
        o.CURRENCY_EXCHANGE_RATE = CURRENCY_EXCHANGE_RATE.String
        o.BILLING_FREQUENCY = BILLING_FREQUENCY.String
        o.TAX_TYPE = TAX_TYPE.String
    }

    return o, nil
}

func GetInvoiceEventOnBehalfBySeqNo(eventSeqNo string) (string, error) {
    s := ""
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return s, nil
    }

    q := `SELECT ON_BEHALF_OF FROM INTF_INT_EINVOICE_EVENTS WHERE EVENT_SEQ_NO = :eventSeqNo FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q, eventSeqNo)
    if err != nil {
        utils.LogError(err)
        return s, err
    }

    defer rows.Close()

    var ON_BEHALF_OF sql.NullString

    if rows.Next() {
        err := rows.Scan(&ON_BEHALF_OF)

        if err != nil {
            utils.LogError(err)
            return s, err
        }

        s = ON_BEHALF_OF.String
    }

    return s, nil
}

func GetInvoiceEventBySeqNo(eventSeqNo string) (dbmodel.INTF_INT_EINVOICE_EVENTS, error) {
    o := dbmodel.INTF_INT_EINVOICE_EVENTS{}
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EVENT_SEQ_NO, EINVOICE_TYPE_CODE, EINVOICE_CODE, EINVOICE_ORG_CODE, EINVOICE_ORG_CODE_ADD, EINVOICE_ORG_REF_NO, EINVOICE_DATE,
        BILLING_DATE, PAYMENT_MODE, SUPPLIER_BANK_ACC, PAYMENT_TERMS, PRE_PAYMENT_AMT,
        PRE_PAYMENT_DATE, PRE_PAYMENT_REF_NO, BILL_REF_NO, TOTAL_EXCLUDING_TAX, TOTAL_INCLUDING_TAX,
        TOTAL_PAYABLE_AMT, TOTAL_NET_AMT, TOTAL_TAX_AMT, ROUNDING_AMT, TOTAL_TAX_AMT_PER_TAX_TYPE,
        TOTAL_TAXABLE_AMT_PER_TAX_TYPE, TAX_EXEMPTION_DETAILS, TAX_EXEMPTION_AMT, ON_BEHALF_OF
        FROM INTF_INT_EINVOICE_EVENTS
        WHERE EVENT_SEQ_NO = :eventSeqNo
        ORDER BY CREATION_DATE_TIME FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q, eventSeqNo)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    var (
        EVENT_SEQ_NO                   sql.NullString
        EINVOICE_TYPE_CODE             sql.NullString
        EINVOICE_CODE                  sql.NullString
        EINVOICE_ORG_CODE              sql.NullString
        EINVOICE_ORG_CODE_ADD          sql.NullString
        EINVOICE_ORG_REF_NO            sql.NullString
        EINVOICE_DATE                  sql.NullString
        BILLING_DATE                   sql.NullString
        PAYMENT_MODE                   sql.NullString
        SUPPLIER_BANK_ACC              sql.NullString
        PAYMENT_TERMS                  sql.NullString
        PRE_PAYMENT_AMT                sql.NullFloat64
        PRE_PAYMENT_DATE               sql.NullString
        PRE_PAYMENT_REF_NO             sql.NullString
        BILL_REF_NO                    sql.NullString
        TOTAL_EXCLUDING_TAX            sql.NullFloat64
        TOTAL_INCLUDING_TAX            sql.NullFloat64
        TOTAL_PAYABLE_AMT              sql.NullFloat64
        TOTAL_NET_AMT                  sql.NullFloat64
        TOTAL_TAX_AMT                  sql.NullFloat64
        ROUNDING_AMT                   sql.NullFloat64
        TOTAL_TAX_AMT_PER_TAX_TYPE     sql.NullFloat64
        TOTAL_TAXABLE_AMT_PER_TAX_TYPE sql.NullFloat64
        TAX_EXEMPTION_DETAILS          sql.NullString
        TAX_EXEMPTION_AMT              sql.NullFloat64
        ON_BEHALF_OF                   sql.NullString
    )

    if rows.Next() {
        err := rows.Scan(&EVENT_SEQ_NO, &EINVOICE_TYPE_CODE, &EINVOICE_CODE, &EINVOICE_ORG_CODE, &EINVOICE_ORG_CODE_ADD, &EINVOICE_ORG_REF_NO, &EINVOICE_DATE, &BILLING_DATE,
            &PAYMENT_MODE, &SUPPLIER_BANK_ACC, &PAYMENT_TERMS, &PRE_PAYMENT_AMT, &PRE_PAYMENT_DATE,
            &PRE_PAYMENT_REF_NO, &BILL_REF_NO, &TOTAL_EXCLUDING_TAX, &TOTAL_INCLUDING_TAX, &TOTAL_PAYABLE_AMT,
            &TOTAL_NET_AMT, &TOTAL_TAX_AMT, &ROUNDING_AMT, &TOTAL_TAX_AMT_PER_TAX_TYPE, &TOTAL_TAXABLE_AMT_PER_TAX_TYPE,
            &TAX_EXEMPTION_DETAILS, &TAX_EXEMPTION_AMT, &ON_BEHALF_OF)

        if err != nil {
            utils.LogError(err)
            return o, err
        }

        o.EVENT_SEQ_NO = EVENT_SEQ_NO.String
        o.EINVOICE_TYPE_CODE = EINVOICE_TYPE_CODE.String
        o.EINVOICE_CODE = EINVOICE_CODE.String
        o.EINVOICE_ORG_CODE_ADD = EINVOICE_ORG_CODE_ADD.String
        o.EINVOICE_ORG_CODE = EINVOICE_ORG_CODE.String
        o.EINVOICE_ORG_REF_NO = EINVOICE_ORG_REF_NO.String
        o.EINVOICE_DATE = EINVOICE_DATE.String
        o.BILLING_DATE = BILLING_DATE.String

        o.PAYMENT_MODE = PAYMENT_MODE.String
        o.SUPPLIER_BANK_ACC = SUPPLIER_BANK_ACC.String
        o.PAYMENT_TERMS = PAYMENT_TERMS.String
        o.PRE_PAYMENT_AMT = PRE_PAYMENT_AMT.Float64
        o.PRE_PAYMENT_DATE = PRE_PAYMENT_DATE.String

        o.PRE_PAYMENT_REF_NO = PRE_PAYMENT_REF_NO.String
        o.BILL_REF_NO = BILL_REF_NO.String
        o.TOTAL_EXCLUDING_TAX = TOTAL_EXCLUDING_TAX.Float64
        o.TOTAL_INCLUDING_TAX = TOTAL_INCLUDING_TAX.Float64
        o.TOTAL_PAYABLE_AMT = TOTAL_PAYABLE_AMT.Float64

        o.TOTAL_NET_AMT = TOTAL_NET_AMT.Float64
        o.TOTAL_TAX_AMT = TOTAL_TAX_AMT.Float64
        o.ROUNDING_AMT = ROUNDING_AMT.Float64
        o.TOTAL_TAX_AMT_PER_TAX_TYPE = TOTAL_TAX_AMT_PER_TAX_TYPE.Float64
        o.TOTAL_TAXABLE_AMT_PER_TAX_TYPE = TOTAL_TAXABLE_AMT_PER_TAX_TYPE.Float64

        o.TAX_EXEMPTION_DETAILS = TAX_EXEMPTION_DETAILS.String
        o.TAX_EXEMPTION_AMT = TAX_EXEMPTION_AMT.Float64
        o.ON_BEHALF_OF = ON_BEHALF_OF.String
    }

    return o, nil
}

func GetInvoiceEvent() (dbmodel.INTF_INT_EINVOICE_EVENTS, error) {
    o := dbmodel.INTF_INT_EINVOICE_EVENTS{}
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EVENT_SEQ_NO, EINVOICE_TYPE_CODE, EINVOICE_CODE, EINVOICE_ORG_CODE, EINVOICE_ORG_CODE_ADD, EINVOICE_ORG_REF_NO, EINVOICE_DATE,
        BILLING_DATE, PAYMENT_MODE, SUPPLIER_BANK_ACC, PAYMENT_TERMS, PRE_PAYMENT_AMT,
        PRE_PAYMENT_DATE, PRE_PAYMENT_REF_NO, BILL_REF_NO, TOTAL_EXCLUDING_TAX, TOTAL_INCLUDING_TAX,
        TOTAL_PAYABLE_AMT, TOTAL_NET_AMT, TOTAL_TAX_AMT, ROUNDING_AMT, TOTAL_TAX_AMT_PER_TAX_TYPE,
        TOTAL_TAXABLE_AMT_PER_TAX_TYPE, TAX_EXEMPTION_DETAILS, TAX_EXEMPTION_AMT, ON_BEHALF_OF
        FROM INTF_INT_EINVOICE_EVENTS
        WHERE PROCESSED_FLG = 'N'
        ORDER BY CREATION_DATE_TIME FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    var (
        EVENT_SEQ_NO                   sql.NullString
        EINVOICE_TYPE_CODE             sql.NullString
        EINVOICE_CODE                  sql.NullString
        EINVOICE_ORG_CODE              sql.NullString
        EINVOICE_ORG_CODE_ADD          sql.NullString
        EINVOICE_ORG_REF_NO            sql.NullString
        EINVOICE_DATE                  sql.NullString
        BILLING_DATE                   sql.NullString
        PAYMENT_MODE                   sql.NullString
        SUPPLIER_BANK_ACC              sql.NullString
        PAYMENT_TERMS                  sql.NullString
        PRE_PAYMENT_AMT                sql.NullFloat64
        PRE_PAYMENT_DATE               sql.NullString
        PRE_PAYMENT_REF_NO             sql.NullString
        BILL_REF_NO                    sql.NullString
        TOTAL_EXCLUDING_TAX            sql.NullFloat64
        TOTAL_INCLUDING_TAX            sql.NullFloat64
        TOTAL_PAYABLE_AMT              sql.NullFloat64
        TOTAL_NET_AMT                  sql.NullFloat64
        TOTAL_TAX_AMT                  sql.NullFloat64
        ROUNDING_AMT                   sql.NullFloat64
        TOTAL_TAX_AMT_PER_TAX_TYPE     sql.NullFloat64
        TOTAL_TAXABLE_AMT_PER_TAX_TYPE sql.NullFloat64
        TAX_EXEMPTION_DETAILS          sql.NullString
        TAX_EXEMPTION_AMT              sql.NullFloat64
        ON_BEHALF_OF                   sql.NullString
    )

    if rows.Next() {
        err := rows.Scan(&EVENT_SEQ_NO, &EINVOICE_TYPE_CODE, &EINVOICE_CODE, &EINVOICE_ORG_CODE, &EINVOICE_ORG_CODE_ADD, &EINVOICE_ORG_REF_NO, &EINVOICE_DATE, &BILLING_DATE,
            &PAYMENT_MODE, &SUPPLIER_BANK_ACC, &PAYMENT_TERMS, &PRE_PAYMENT_AMT, &PRE_PAYMENT_DATE,
            &PRE_PAYMENT_REF_NO, &BILL_REF_NO, &TOTAL_EXCLUDING_TAX, &TOTAL_INCLUDING_TAX, &TOTAL_PAYABLE_AMT,
            &TOTAL_NET_AMT, &TOTAL_TAX_AMT, &ROUNDING_AMT, &TOTAL_TAX_AMT_PER_TAX_TYPE, &TOTAL_TAXABLE_AMT_PER_TAX_TYPE,
            &TAX_EXEMPTION_DETAILS, &TAX_EXEMPTION_AMT, &ON_BEHALF_OF)

        if err != nil {
            utils.LogError(err)
            return o, err
        }

        o.EVENT_SEQ_NO = EVENT_SEQ_NO.String
        o.EINVOICE_TYPE_CODE = EINVOICE_TYPE_CODE.String
        o.EINVOICE_CODE = EINVOICE_CODE.String
        o.EINVOICE_ORG_CODE = EINVOICE_ORG_CODE.String
        o.EINVOICE_ORG_CODE_ADD = EINVOICE_ORG_CODE_ADD.String
        o.EINVOICE_ORG_REF_NO = EINVOICE_ORG_REF_NO.String
        o.EINVOICE_DATE = EINVOICE_DATE.String
        o.BILLING_DATE = BILLING_DATE.String

        o.PAYMENT_MODE = PAYMENT_MODE.String
        o.SUPPLIER_BANK_ACC = SUPPLIER_BANK_ACC.String
        o.PAYMENT_TERMS = PAYMENT_TERMS.String
        o.PRE_PAYMENT_AMT = PRE_PAYMENT_AMT.Float64
        o.PRE_PAYMENT_DATE = PRE_PAYMENT_DATE.String

        o.PRE_PAYMENT_REF_NO = PRE_PAYMENT_REF_NO.String
        o.BILL_REF_NO = BILL_REF_NO.String
        o.TOTAL_EXCLUDING_TAX = TOTAL_EXCLUDING_TAX.Float64
        o.TOTAL_INCLUDING_TAX = TOTAL_INCLUDING_TAX.Float64
        o.TOTAL_PAYABLE_AMT = TOTAL_PAYABLE_AMT.Float64

        o.TOTAL_NET_AMT = TOTAL_NET_AMT.Float64
        o.TOTAL_TAX_AMT = TOTAL_TAX_AMT.Float64
        o.ROUNDING_AMT = ROUNDING_AMT.Float64
        o.TOTAL_TAX_AMT_PER_TAX_TYPE = TOTAL_TAX_AMT_PER_TAX_TYPE.Float64
        o.TOTAL_TAXABLE_AMT_PER_TAX_TYPE = TOTAL_TAXABLE_AMT_PER_TAX_TYPE.Float64

        o.TAX_EXEMPTION_DETAILS = TAX_EXEMPTION_DETAILS.String
        o.TAX_EXEMPTION_AMT = TAX_EXEMPTION_AMT.Float64
        o.ON_BEHALF_OF = ON_BEHALF_OF.String
    }

    return o, nil
}

func GetInvoiceSupplier(eventSeqNo string) (dbmodel.INTF_INT_EINVOICE_SUPPLIER, error) {
    o := dbmodel.INTF_INT_EINVOICE_SUPPLIER{}
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EVENT_SEQ_NO, SUPPLIER_NAME, SUPPLIER_TIN, SUPPLIER_REG_ID, SUPPLIER_SST_REG_NO,
        SUPPLIER_TOURISM_TAX_REG_NO, SUPPLIER_EMAIL, SUPPLIER_MSIC_CODE, SUPPLIER_BIZ_ACTY_DESC, ADDRESS_0,
        ADDRESS_1, ADDRESS_2, ADDRESS_POSTAL, ADDRESS_CITY, ADDRESS_STATE,
        ADDRESS_COUNTRY, CONTACT_NO, SUPPLIER_REG_SCHEME_ID, SUPPLIER_TIN_SCHEME_ID
        FROM INTF_INT_EINVOICE_SUPPLIER
        WHERE EVENT_SEQ_NO = :eventSeqNo
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q, eventSeqNo)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    var (
        EVENT_SEQ_NO                sql.NullString
        SUPPLIER_NAME               sql.NullString
        SUPPLIER_TIN                sql.NullString
        SUPPLIER_REG_ID             sql.NullString
        SUPPLIER_SST_REG_NO         sql.NullString
        SUPPLIER_TOURISM_TAX_REG_NO sql.NullString
        SUPPLIER_EMAIL              sql.NullString
        SUPPLIER_MSIC_CODE          sql.NullString
        SUPPLIER_BIZ_ACTY_DESC      sql.NullString
        ADDRESS_0                   sql.NullString
        ADDRESS_1                   sql.NullString
        ADDRESS_2                   sql.NullString
        ADDRESS_POSTAL              sql.NullString
        ADDRESS_CITY                sql.NullString
        ADDRESS_STATE               sql.NullString
        ADDRESS_COUNTRY             sql.NullString
        CONTACT_NO                  sql.NullString
        SUPPLIER_REG_SCHEME_ID      sql.NullString
        SUPPLIER_TIN_SCHEME_ID      sql.NullString
    )

    if rows.Next() {
        err := rows.Scan(&EVENT_SEQ_NO, &SUPPLIER_NAME, &SUPPLIER_TIN, &SUPPLIER_REG_ID, &SUPPLIER_SST_REG_NO,
            &SUPPLIER_TOURISM_TAX_REG_NO, &SUPPLIER_EMAIL, &SUPPLIER_MSIC_CODE, &SUPPLIER_BIZ_ACTY_DESC, &ADDRESS_0,
            &ADDRESS_1, &ADDRESS_2, &ADDRESS_POSTAL, &ADDRESS_CITY, &ADDRESS_STATE, &ADDRESS_COUNTRY, &CONTACT_NO,
            &SUPPLIER_REG_SCHEME_ID, &SUPPLIER_TIN_SCHEME_ID)

        if err != nil {
            utils.LogError(err)
            return o, err
        }

        o.EVENT_SEQ_NO = EVENT_SEQ_NO.String
        o.SUPPLIER_NAME = SUPPLIER_NAME.String
        o.SUPPLIER_TIN = SUPPLIER_TIN.String
        o.SUPPLIER_REG_ID = SUPPLIER_REG_ID.String
        o.SUPPLIER_SST_REG_NO = SUPPLIER_SST_REG_NO.String

        o.SUPPLIER_TOURISM_TAX_REG_NO = SUPPLIER_TOURISM_TAX_REG_NO.String
        o.SUPPLIER_EMAIL = SUPPLIER_EMAIL.String
        o.SUPPLIER_MSIC_CODE = SUPPLIER_MSIC_CODE.String
        o.SUPPLIER_BIZ_ACTY_DESC = SUPPLIER_BIZ_ACTY_DESC.String
        o.ADDRESS_0 = ADDRESS_0.String

        o.ADDRESS_1 = ADDRESS_1.String
        o.ADDRESS_2 = ADDRESS_2.String
        o.ADDRESS_POSTAL = strings.TrimSpace(ADDRESS_POSTAL.String)
        o.ADDRESS_CITY = ADDRESS_CITY.String
        o.ADDRESS_STATE = ADDRESS_STATE.String
        o.ADDRESS_COUNTRY = ADDRESS_COUNTRY.String
        o.CONTACT_NO = CONTACT_NO.String

        o.SUPPLIER_REG_SCHEME_ID = SUPPLIER_REG_SCHEME_ID.String
        o.SUPPLIER_TIN_SCHEME_ID = SUPPLIER_TIN_SCHEME_ID.String
    }

    return o, nil
}

func GetInvoiceBuyer(eventSeqNo string) (dbmodel.INTF_INT_EINVOICE_BUYER, error) {
    o := dbmodel.INTF_INT_EINVOICE_BUYER{}
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT EVENT_SEQ_NO, BUYER_NAME, BUYER_TIN, BUYER_REG_ID, BUYER_SST_REG_NO,
        BUYER_EMAIL, ADDRESS_0, ADDRESS_1, ADDRESS_2, ADDRESS_POSTAL,
        ADDRESS_CITY, ADDRESS_STATE, ADDRESS_COUNTRY, CONTACT_NO, BUYER_REG_SCHEME_ID, BUYER_TIN_SCHEME_ID
        FROM INTF_INT_EINVOICE_BUYER
        WHERE EVENT_SEQ_NO = :eventSeqNo
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q, eventSeqNo)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    var (
        EVENT_SEQ_NO        sql.NullString
        BUYER_NAME          sql.NullString
        BUYER_TIN           sql.NullString
        BUYER_REG_ID        sql.NullString
        BUYER_SST_REG_NO    sql.NullString
        BUYER_EMAIL         sql.NullString
        ADDRESS_0           sql.NullString
        ADDRESS_1           sql.NullString
        ADDRESS_2           sql.NullString
        ADDRESS_POSTAL      sql.NullString
        ADDRESS_CITY        sql.NullString
        ADDRESS_STATE       sql.NullString
        ADDRESS_COUNTRY     sql.NullString
        CONTACT_NO          sql.NullString
        BUYER_REG_SCHEME_ID sql.NullString
        BUYER_TIN_SCHEME_ID sql.NullString
    )

    if rows.Next() {
        err := rows.Scan(&EVENT_SEQ_NO, &BUYER_NAME, &BUYER_TIN, &BUYER_REG_ID, &BUYER_SST_REG_NO,
            &BUYER_EMAIL, &ADDRESS_0, &ADDRESS_1, &ADDRESS_2, &ADDRESS_POSTAL,
            &ADDRESS_CITY, &ADDRESS_STATE, &ADDRESS_COUNTRY, &CONTACT_NO, &BUYER_REG_SCHEME_ID, &BUYER_TIN_SCHEME_ID)

        if err != nil {
            utils.LogError(err)
            return o, err
        }

        o.EVENT_SEQ_NO = EVENT_SEQ_NO.String
        o.BUYER_NAME = BUYER_NAME.String
        o.BUYER_TIN = BUYER_TIN.String
        o.BUYER_REG_ID = BUYER_REG_ID.String
        o.BUYER_SST_REG_NO = BUYER_SST_REG_NO.String

        o.BUYER_EMAIL = BUYER_EMAIL.String
        o.ADDRESS_0 = ADDRESS_0.String
        o.ADDRESS_1 = ADDRESS_1.String
        o.ADDRESS_2 = ADDRESS_2.String
        o.ADDRESS_POSTAL = ADDRESS_POSTAL.String

        o.ADDRESS_CITY = ADDRESS_CITY.String
        o.ADDRESS_STATE = ADDRESS_STATE.String
        o.ADDRESS_COUNTRY = ADDRESS_COUNTRY.String
        o.CONTACT_NO = CONTACT_NO.String
        o.BUYER_REG_SCHEME_ID = BUYER_REG_SCHEME_ID.String
        o.BUYER_TIN_SCHEME_ID = BUYER_TIN_SCHEME_ID.String

        if o.BUYER_REG_SCHEME_ID != "PASSPORT" {
            // o.BUYER_TIN = "EI00000000010"
            if len(strings.TrimSpace(o.BUYER_REG_ID)) == 12 && o.BUYER_REG_SCHEME_ID == "" {
                o.BUYER_REG_SCHEME_ID = "NRIC"
            }
        } else {
            o.BUYER_TIN = "EI00000000020"
        }
    }

    return o, nil
}

func GetSubmissionInvCodes(eventSeqNo string) ([]string, error) {
    ls := make([]string, 0)
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return ls, nil
    }

    q := `SELECT DISTINCT IRB_SUBMISSION_INV_CODE FROM INTF_INT_EINVOICE_LINE_ITEM WHERE EVENT_SEQ_NO = :eventSeqNo`
    rows, err := db.Query(q, eventSeqNo)
    if err != nil {
        utils.LogError(err)
        return ls, err
    }

    defer rows.Close()

    var r sql.NullString

    for rows.Next() {
        err := rows.Scan(&r)

        if err != nil {
            utils.LogError(err)
            continue
        }

        ls = append(ls, r.String)
    }

    return ls, nil
}

func GetInvoiceLineItem(submissionInvCode string) ([]dbmodel.INTF_INT_EINVOICE_LINE_ITEM, error) {
    ls := make([]dbmodel.INTF_INT_EINVOICE_LINE_ITEM, 0)
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return ls, nil
    }

    q := `SELECT EVENT_SEQ_NO, CLASSIFICATION_CODE, ITEM_DESC, UNIT_PRICE, TAX_TYPE, 
        TAX_RATE, TAX_AMT, TAX_EXEMPTION_DESC, TAX_EXMEMPTED_AMT, SUBTOTAL, 
        TOTAL_EXCLUDING_TAX, QUANTITY, MEASUREMENT, DISCOUNT_RATE, DISCOUNT_AMT, 
        CHARGE_RATE, CHARGE_AMT, IRB_SUBMISSION_INV_CODE, EINVOICE_ORG_CODE, EINVOICE_ORG_CODE_ADD, EINVOICE_ORG_REF_NO
        FROM INTF_INT_EINVOICE_LINE_ITEM WHERE IRB_SUBMISSION_INV_CODE = :submissionInvCode`
    rows, err := db.Query(q, submissionInvCode)
    if err != nil {
        utils.LogError(err)
        return ls, err
    }

    defer rows.Close()

    var (
        EVENT_SEQ_NO            sql.NullString
        CLASSIFICATION_CODE     sql.NullString
        ITEM_DESC               sql.NullString
        UNIT_PRICE              sql.NullFloat64
        TAX_TYPE                sql.NullString
        TAX_RATE                sql.NullFloat64
        TAX_AMT                 sql.NullFloat64
        TAX_EXEMPTION_DESC      sql.NullString
        TAX_EXMEMPTED_AMT       sql.NullFloat64
        SUBTOTAL                sql.NullFloat64
        TOTAL_EXCLUDING_TAX     sql.NullFloat64
        QUANTITY                sql.NullFloat64
        MEASUREMENT             sql.NullString
        DISCOUNT_RATE           sql.NullFloat64
        DISCOUNT_AMT            sql.NullFloat64
        CHARGE_RATE             sql.NullFloat64
        CHARGE_AMT              sql.NullFloat64
        IRB_SUBMISSION_INV_CODE sql.NullString
        EINVOICE_ORG_CODE       sql.NullString
        EINVOICE_ORG_CODE_ADD   sql.NullString
        EINVOICE_ORG_REF_NO     sql.NullString
    )

    n := 1

    for rows.Next() {
        err := rows.Scan(&EVENT_SEQ_NO, &CLASSIFICATION_CODE, &ITEM_DESC, &UNIT_PRICE, &TAX_TYPE,
            &TAX_RATE, &TAX_AMT, &TAX_EXEMPTION_DESC, &TAX_EXMEMPTED_AMT, &SUBTOTAL,
            &TOTAL_EXCLUDING_TAX, &QUANTITY, &MEASUREMENT, &DISCOUNT_RATE, &DISCOUNT_AMT,
            &CHARGE_RATE, &CHARGE_AMT, &IRB_SUBMISSION_INV_CODE, &EINVOICE_ORG_CODE, &EINVOICE_ORG_CODE_ADD, &EINVOICE_ORG_REF_NO)

        if err != nil {
            utils.LogError(err)
            continue
        }

        id := fmt.Sprintf("%03d", n)
        o := dbmodel.INTF_INT_EINVOICE_LINE_ITEM{
            ID:                  id,
            EVENT_SEQ_NO:        EVENT_SEQ_NO.String,
            CLASSIFICATION_CODE: CLASSIFICATION_CODE.String,
            ITEM_DESC:           ITEM_DESC.String,
            UNIT_PRICE:          UNIT_PRICE.Float64,
            TAX_TYPE:            TAX_TYPE.String,

            TAX_RATE:           TAX_RATE.Float64,
            TAX_AMT:            TAX_AMT.Float64,
            TAX_EXEMPTION_DESC: TAX_EXEMPTION_DESC.String,
            TAX_EXMEMPTED_AMT:  TAX_EXMEMPTED_AMT.Float64,
            SUBTOTAL:           SUBTOTAL.Float64,

            TOTAL_EXCLUDING_TAX: TOTAL_EXCLUDING_TAX.Float64,
            QUANTITY:            QUANTITY.Float64,
            MEASUREMENT:         MEASUREMENT.String,
            DISCOUNT_RATE:       DISCOUNT_RATE.Float64,
            DISCOUNT_AMT:        DISCOUNT_AMT.Float64,

            CHARGE_RATE:             CHARGE_RATE.Float64,
            CHARGE_AMT:              CHARGE_AMT.Float64,
            IRB_SUBMISSION_INV_CODE: IRB_SUBMISSION_INV_CODE.String,
            EINVOICE_ORG_CODE:       EINVOICE_ORG_CODE.String,
            EINVOICE_ORG_CODE_ADD:   EINVOICE_ORG_CODE_ADD.String,
            EINVOICE_ORG_REF_NO:     EINVOICE_ORG_REF_NO.String,
        }
        o.TOTAL_EXCLUDING_TAX = o.SUBTOTAL - o.DISCOUNT_AMT + o.CHARGE_AMT
        if o.ITEM_DESC == "" {
            o.ITEM_DESC = "?"
        }

        if o.TAX_AMT > 0 && o.TAX_TYPE == "06" {
            o.TAX_AMT = 0
        }

        ls = append(ls, o)
        n = n + 1
    }

    return ls, nil
}

func UpdateInvoiceEvent(eventSeqNo string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE INTF_INT_EINVOICE_EVENTS SET PROCESSED_FLG = 'Y', ERROR_MESSAGE = NULL, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(eventSeqNo)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        db.Exec(q, eventSeqNo)
    }
}

func UpdateInvoiceEventProcessing(eventSeqNo string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE INTF_INT_EINVOICE_EVENTS SET PROCESSED_FLG = 'Y', ERROR_MESSAGE = NULL, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(eventSeqNo)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        db.Exec(q, eventSeqNo)
    }
}

func UpdateInvoiceEventRejected(eventSeqNo string, errms string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE INTF_INT_EINVOICE_EVENTS SET PROCESSED_FLG = 'Y', ERROR_MESSAGE = :errms, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(errms, eventSeqNo)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        db.Exec(q, errms, eventSeqNo)
    }
}

func UpdateInvoiceEventFailed(eventSeqNo string, errms string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE INTF_INT_EINVOICE_EVENTS SET PROCESSED_FLG = 'Y', ERROR_MESSAGE = :errms, PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE EVENT_SEQ_NO = :eventSeqNo`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(errms, eventSeqNo)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        db.Exec(q, errms, eventSeqNo)
    }
}

func InvoiceSubmitted(eventSeqNo string, einvoiceCode string, statusCode int, md fiber.Map) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    tx, err := db.Begin()
    if err != nil {
        utils.LogError(err)
        return
    }

    UpdateInvoiceEvent(eventSeqNo, tx)
    InsertSubmittedDocAccepted(eventSeqNo, einvoiceCode, statusCode, md, tx)
    InsertSubmittedDocRejected(eventSeqNo, einvoiceCode, statusCode, md, tx)

    err = tx.Commit()
    if err != nil {
        utils.LogError(err)
    }
}

func InvoiceRejected(eventSeqNo string, einvoiceCode string, statusCode int, md fiber.Map) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    tx, err := db.Begin()
    if err != nil {
        utils.LogError(err)
        return
    }

    UpdateInvoiceEventRejected(eventSeqNo, fmt.Sprintf("%d", statusCode), tx)
    InsertSubmittedDocRejected(eventSeqNo, einvoiceCode, statusCode, md, tx)

    err = tx.Commit()
    if err != nil {
        utils.LogError(err)
    }
}

func InsertSubmittedDocAccepted(eventSeqNo string, einvoiceCode string, statusCode int, md fiber.Map, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `INSERT INTO EINVOICE_SUBMITTED_DOC 
        (SUBMISSION_UID, SUBMISSION_DATETIME, SUBMISSION_HTTP_STATUS_CODE, SUBMISSION_STATUS, DOCUMENT_UUID, SUBMISSION_INVOICE_CODE_NO, EVENT_SEQ_NO, EINVOICE_CODE, PROCESSED_FLAG, PROCESS_DATE_TIME)
        VALUES(:submissionUid, CURRENT_TIMESTAMP, :httpStatus, :status, :uuid, :invoiceCodeNumber, :eventSeqNo, :einvoiceCode, 'N', CURRENT_TIMESTAMP)`
    stmt, err := tx.Prepare(q)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
        return
    }

    defer stmt.Close()

    acceptedDocuments := md["acceptedDocuments"].([]any)
    for _, doc := range acceptedDocuments {
        acceptedDocument := doc.(map[string]any)
        invoiceCodeNumber := acceptedDocument["invoiceCodeNumber"].(string)
        uuid := acceptedDocument["uuid"].(string)
        status := "Accepted"
        httpStatus := fmt.Sprintf("%d", statusCode)
        submissionUid := md["submissionUid"].(string)

        _, err := stmt.Exec(submissionUid, httpStatus, status, uuid, invoiceCodeNumber, eventSeqNo, einvoiceCode)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            break
        }
    }
}

func InsertSubmittedDocRejected(eventSeqNo string, einvoiceCode string, statusCode int, md fiber.Map, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `INSERT INTO EINVOICE_SUBMITTED_DOC 
        (SUBMISSION_DATETIME, SUBMISSION_HTTP_STATUS_CODE, SUBMISSION_STATUS, SUBMISSION_ERROR, EVENT_SEQ_NO, EINVOICE_CODE, PROCESSED_FLAG, PROCESS_DATE_TIME)
        VALUES(CURRENT_TIMESTAMP, :httpStatus, :status, :errms, :eventSeqNo, :einvoiceCode, 'R', CURRENT_TIMESTAMP)`
    stmt, err := tx.Prepare(q)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
        return
    }

    defer stmt.Close()

    rejectedDocuments := md["rejectedDocuments"].([]any)
    for _, doc := range rejectedDocuments {
        rejectedDocument := doc.(map[string]any)
        merr := rejectedDocument["error"].(map[string]any)
        errms := merr["message"].(string)
        if merr["details"] != nil {
            errdetls := merr["details"].([]any)
            if errdetls != nil {
                ls := make([]string, 0)
                for j := range errdetls {
                    errdet := errdetls[j].(map[string]any)
                    s := errdet["message"].(string)
                    ls = append(ls, s)
                }

                errms = strings.Join(ls, "|")
                if len(errms) > 300 {
                    errms = errms[:300]
                }
            }
        }

        status := "Rejected"
        httpStatus := fmt.Sprintf("%d", statusCode)

        _, err := stmt.Exec(httpStatus, status, errms, eventSeqNo, einvoiceCode)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            break
        }
    }
}

func SubmittedDocDetail(uuid string, md fiber.Map, ver string) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    tx, err := db.Begin()
    if err != nil {
        utils.LogError(err)
        return
    }

    InsertSubmittedDocDetail(md, ver, tx)
    UpdateInvoiceSubmittedDoc(uuid, tx)

    longId := md["longId"].(string)
    if longId != "" {
        data, err := utils.GetQrBase64(uuid, longId)
        if err != nil {
            tx.Rollback()
            return
        }

        UpdateInvoiceSubmittedDocQr(uuid, data, tx)
    }

    err = tx.Commit()
    if err != nil {
        utils.LogError(err)
    }
}

func InsertSubmittedDocDetail(md fiber.Map, ver string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    uuid := md["uuid"].(string)
    longId := md["longId"].(string)
    internalId := md["internalId"].(string)
    typeName := md["typeName"].(string)

    issuerTin := md["issuerTin"].(string)
    issuerName := md["issuerName"].(string)
    receiverId := md["receiverId"].(string)
    receiverName := md["receiverName"].(string)
    dateTimeIssued := md["dateTimeIssued"].(string)

    dateTimeReceived := md["dateTimeReceived"].(string)
    var dateTimeValidated string
    if md["dateTimeValidated"] != nil {
        dateTimeValidated = md["dateTimeValidated"].(string)
    }

    totalExcludingTax := md["totalExcludingTax"].(float64)
    totalDiscount := md["totalDiscount"].(float64)
    totalNetAmount := md["totalNetAmount"].(float64)

    totalPayableAmount := md["totalPayableAmount"].(float64)
    status := md["status"].(string)
    var cancelDateTime string
    if md["cancelDateTime"] != nil {
        cancelDateTime = md["cancelDateTime"].(string)
    }

    var rejectRequestDateTime string
    if md["rejectRequestDateTime"] != nil {
        rejectRequestDateTime = md["rejectRequestDateTime"].(string)
    }

    var documentStatusReason string
    if md["documentStatusReason"] != nil {
        documentStatusReason = md["documentStatusReason"].(string)
    }

    createdByUserId := md["createdByUserId"].(string)

    var validationResults map[string]any = nil
    vStatus := ""
    if md["validationResults"] != nil {
        validationResults = md["validationResults"].(map[string]any)
        vStatus = validationResults["status"].(string)
    }

    q := `INSERT INTO EINVOICE_SUBMITTED_DOC_DETAIL
        (DOCUMENT_UUID, LONG_ID, INTERNAL_ID, DOC_TYPE_NAME, DOC_TYPE_VERSION, 
        ISSUER_TIN, ISSUER_NAME, RECEIVER_ID, RECEIVER_NAME, ISSUED_DATETIME, 
        RECEIVED_DATETIME, VALIDATED_DATETIME, TOTAL_EXCLUDING_TAX, TOTAL_DISCOUNT, TOTAL_NET_AMOUNT, 
        TOTAL_PAYABLE_AMOUNT, STATUS, CANCEL_DATETIME, REJECT_REQ_DATETIME, DOC_STATUS_REASON, 
        CREATED_BY_USER, VALIDATION_RESULT_STATUS)
        VALUES(:uuid, :longId, :internalId, :typeName, :ver, 
        :issuerTin, :issuerName, :receiverId, :receiverName, :dateTimeIssued, 
        :dateTimeReceived, :dateTimeValidated, :totalExcludingTax, :totalDiscount, :totalNetAmount, 
        :totalPayableAmount, :status, :cancelDateTime, :rejectRequestDateTime, :documentStatusReason, :createdByUserId, :vStatus)`
    stmt, err := tx.Prepare(q)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
        return
    }

    defer stmt.Close()

    _, err = stmt.Exec(uuid, longId, internalId, typeName, ver,
        issuerTin, issuerName, receiverId, receiverName, dateTimeIssued,
        dateTimeReceived, dateTimeValidated, totalExcludingTax, totalDiscount, totalNetAmount,
        totalPayableAmount, status, cancelDateTime, rejectRequestDateTime, documentStatusReason, createdByUserId, vStatus)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
        return
    }

    if status == "Invalid" {
        qe := `INSERT INTO EINVOICE_VALIDATION_RESULTS
            (DOCUMENT_UUID, VALIDATION_STEP_NAME, VALIDATION_STEP_STATUS, VALIDATION_STEP_ERROR, VALIDATION_STEP_INNER_ERROR)
            VALUES(:uuid, :vname, :vstat, :verrorError, :vie)`
        stmte, err := tx.Prepare(qe)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmte.Close()

        validationSteps := validationResults["validationSteps"].([]any)
        for _, validationStep := range validationSteps {
            vs := validationStep.(map[string]any)
            vstat := vs["status"].(string)
            if vstat == "Invalid" {
                vname := vs["name"].(string)
                verror := vs["error"].(map[string]any)
                verrorError := verror["error"].(string)
                verrorInnerError := verror["innerError"].([]any)
                ls := make([]string, 0)
                for _, errorInnerError := range verrorInnerError {
                    innerError := errorInnerError.(map[string]any)
                    ie := innerError["error"].(string)
                    ls = append(ls, ie)
                }

                vie := strings.Join(ls, "|")
                _, err := stmte.Exec(uuid, vname, vstat, verrorError, vie)
                if err != nil {
                    tx.Rollback()
                    utils.LogError(err)
                    break
                }
            }
        }
    }
}

func GetInvoiceSubmittedDoc() (dbmodel.EINVOICE_SUBMITTED_DOC, error) {
    o := dbmodel.EINVOICE_SUBMITTED_DOC{}
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return o, nil
    }

    q := `SELECT SUBMISSION_UID, DOCUMENT_UUID FROM EINVOICE_SUBMITTED_DOC WHERE PROCESSED_FLAG = 'N' ORDER BY PROCESS_DATE_TIME FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return o, err
    }

    defer rows.Close()

    var (
        SUBMISSION_UID sql.NullString
        DOCUMENT_UUID  sql.NullString
    )

    if rows.Next() {
        err := rows.Scan(&SUBMISSION_UID, &DOCUMENT_UUID)

        if err != nil {
            utils.LogError(err)
            return o, err
        }

        o.SUBMISSION_UID = SUBMISSION_UID.String
        o.DOCUMENT_UUID = DOCUMENT_UUID.String
    }

    return o, nil
}

func UpdateInvoiceSubmittedDocSuspended() {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_DOC SET SUBMISSION_ERROR = 'API call ends at Submitted status', PROCESSED_FLAG = 'X', PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE PROCESSED_FLAG = 'N' AND SUBMISSION_DATETIME <= TRUNC(SYSDATE) - 3`
    db.Exec(q)
}

func UpdateInvoiceSubmittedDocProcessDateTime(uuid string) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_DOC SET PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE DOCUMENT_UUID = :uuid`
    db.Exec(q, uuid)
}

func UpdateInvoiceSubmittedDoc(uuid string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_DOC SET PROCESSED_FLAG = 'Y', PROCESS_DATE_TIME = CURRENT_TIMESTAMP WHERE DOCUMENT_UUID = :uuid`
    stmt, err := tx.Prepare(q)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
        return
    }

    defer stmt.Close()

    _, err = stmt.Exec(uuid)
    if err != nil {
        tx.Rollback()
        utils.LogError(err)
    }
}

func UpdateInvoiceSubmittedDocQr(uuid string, qr string, tx *sql.Tx) {
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return
    }

    q := `UPDATE EINVOICE_SUBMITTED_DOC SET VALIDATION_LINK_QR_BASE64 = :qr WHERE DOCUMENT_UUID = :uuid`
    if tx != nil {
        stmt, err := tx.Prepare(q)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }

        defer stmt.Close()

        _, err = stmt.Exec(qr, uuid)
        if err != nil {
            tx.Rollback()
            utils.LogError(err)
            return
        }
    } else {
        db.Exec(q, qr, uuid)
    }
}

func GetInvoiceSubmittedDocQr(uuid string) ([]byte, error) {
    s := ""
    var data []byte
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return data, nil
    }

    q := `SELECT VALIDATION_LINK_QR_BASE64 FROM EINVOICE_SUBMITTED_DOC WHERE DOCUMENT_UUID = :uuid FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q, uuid)
    if err != nil {
        utils.LogError(err)
        return data, err
    }

    defer rows.Close()

    var VALIDATION_LINK_QR_BASE64 sql.NullString

    if rows.Next() {
        err := rows.Scan(&VALIDATION_LINK_QR_BASE64)

        if err != nil {
            utils.LogError(err)
            return data, err
        }

        s = VALIDATION_LINK_QR_BASE64.String
    } else {
        return nil, nil
    }

    decoded, err := utils.GetQrImage(s)
    if err != nil {
        return data, err
    }

    return decoded, nil
}

func GetInvoiceEventOnBehalfByUUID(uuid string) (string, error) {
    s := ""
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return s, nil
    }

    q := `SELECT ON_BEHALF_OF FROM INTF_INT_EINVOICE_EVENTS 
        WHERE EVENT_SEQ_NO IN (SELECT EVENT_SEQ_NO FROM EINVOICE_SUBMITTED_DOC WHERE DOCUMENT_UUID = :uuid)
        FETCH FIRST 1 ROWS ONLY`
    rows, err := db.Query(q, uuid)
    if err != nil {
        utils.LogError(err)
        return s, err
    }

    defer rows.Close()

    var ON_BEHALF_OF sql.NullString

    if rows.Next() {
        err := rows.Scan(&ON_BEHALF_OF)

        if err != nil {
            utils.LogError(err)
            return s, err
        }

        s = ON_BEHALF_OF.String
    }

    return s, nil
}

func GetInvoicePending() (int, error) {
    var n int = 0
    db := database.GetDb()
    if db == nil {
        utils.LogInfo("db is nil")
        return n, nil
    }

    q := `SELECT COUNT(EVENT_SEQ_NO) FROM INTF_INT_EINVOICE_EVENTS WHERE PROCESSED_FLG = 'N'`
    rows, err := db.Query(q)
    if err != nil {
        utils.LogError(err)
        return n, err
    }

    defer rows.Close()

    if rows.Next() {
        var i sql.NullInt32
        err := rows.Scan(&i)

        if err != nil {
            utils.LogError(err)
            return n, err
        }
        if i.Valid {
           n = int(i.Int32) 
        }
    }

    return n, nil
}
