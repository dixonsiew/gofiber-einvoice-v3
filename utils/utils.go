package utils

import (
    "chilkat"
    "context"
    "crypto/sha256"
    "einvoice/config"
    "einvoice/model"
    b64 "encoding/base64"
    "encoding/json"
    "fmt"
    "math"
    "os"
    "strings"
    "time"

    "github.com/go-playground/validator/v10"
    "github.com/go-resty/resty/v2"
    "github.com/gofiber/fiber/v2"
    "github.com/rs/zerolog"
    qrcode "github.com/skip2/go-qrcode"
    "github.com/ztrue/tracerr"
)

type (
    ErrorResponse struct {
        Error       bool
        FailedField string
        Tag         string
        Value       any
    }

    XValidator struct {
        validator *validator.Validate
    }
)

var (
    validate     = validator.New()
    Setting      model.Setting
    Logger       zerolog.Logger
    iLogger      zerolog.Logger
    appValidator *XValidator
    authToken    string
    intToken     fiber.Map
    client       *resty.Client
)

func SetSetting() {
    client = resty.New()
    Setting = model.Setting{
        DB_URL:        config.Config("DB_URL"),
        DB_PORT:       config.Config("DB_PORT"),
        DB_SERVER:     config.Config("DB_SERVER"),
        DB_SERVICE:    config.Config("DB_SERVICE"),
        DB_USER:       config.Config("DB_USER"),
        DB_PASSWORD:   config.Config("DB_PASSWORD"),
        PORT:          config.Config("PORT"),
        BASE_URL:      config.Config("BASE_URL"),
        API_BASE_URL:  config.Config("API_BASE_URL"),
        CLIENT_ID:     config.Config("CLIENT_ID"),
        CLIENT_SECRET: config.Config("CLIENT_SECRET"),
        DOC_VER:       config.Config("DOC_VER"),
    }
    if Setting.DOC_VER == "1.1" {
        Setting.CERT_NAME = config.Config("CERT_NAME")
        Setting.CERT_PASS = config.Config("CERT_PASS")
    }
}

func SetLogger(runLogFile *os.File) {
    multi := zerolog.MultiLevelWriter(os.Stdout, runLogFile)
    Logger = zerolog.New(multi).Level(zerolog.ErrorLevel).With().Timestamp().Caller().Logger()

    iLogger = zerolog.New(os.Stdout).Level(zerolog.DebugLevel).With().Timestamp().Logger()
}

// func GetLogger() zerolog.Logger {
// 	return Logger
// }

func SetValidator() {
    v := &XValidator{
        validator: validate,
    }
    appValidator = v
}

func GetValidator() *XValidator {
    return appValidator
}

func GetR() *resty.Request {
    return client.R()
}

func SetToken(s string) {
    authToken = s
}

func MakeIntToken() {
    intToken = make(fiber.Map)
}

func SetIntToken(s string, onbehalfof string) {
    intToken[onbehalfof] = s
}

func ClearIntToken() []string {
    ls := make([]string, 0)
    for k := range intToken {
        ls = append(ls, k)
        delete(intToken, k)
    }

    return ls
}

func GetAuthHeader(onbehalfof string) (string, int, error) {
    s := fmt.Sprintf("Bearer %s", authToken)
    if onbehalfof == "" {
        return s, fiber.StatusOK, nil
    }

    val, exists := intToken[onbehalfof]
    if exists {
        s = fmt.Sprintf("Bearer %s", val.(string))
    } else {
        ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
        defer cancel()
        x := fmt.Sprintf("http://localhost:%s/einvoice/login/%s/token", Setting.PORT, onbehalfof)
        res, err := GetR().SetContext(ctx).Get(x)
        statusCode := res.StatusCode()
        if err != nil {
            return "", statusCode, err
        }

        if statusCode != fiber.StatusOK {
            var md fiber.Map
            err := json.Unmarshal(res.Body(), &md)
            if err != nil {
                return "", statusCode, err
            }

            if md["error"] != nil {
                ex := md["error"].(string)
                return "", statusCode, fmt.Errorf("%s", ex)
            } else {
                return "", statusCode, fmt.Errorf("%s", "Unknown Error")
            }
        } else {
            s = fmt.Sprintf("Bearer %s", intToken[onbehalfof].(string))
        }
    }

    return s, fiber.StatusOK, nil
}

func ValidatePayload(data any, c *fiber.Ctx) error {
    errs := GetValidator().Validate(data)
    if len(errs) > 0 && errs[0].Error {
        errMsgs := make([]string, 0)
        for _, err := range errs {
            errMsgs = append(errMsgs, fmt.Sprintf(
                "[%s]: '%v' | Needs to implement '%s'",
                err.FailedField,
                err.Value,
                err.Tag,
            ))
        }

        return &fiber.Error{
            Code:    fiber.ErrBadRequest.Code,
            Message: strings.Join(errMsgs, " and "),
        }
    }

    return nil
}

func Relogin() int {
    port := Setting.PORT
    s := fmt.Sprintf("http://localhost:%s/einvoice/login/token", port)
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    res, _ := GetR().SetContext(ctx).Get(s)
    return res.StatusCode()
}

func GetBuyerTin(val string, idType string, c *fiber.Ctx) string {
    port := Setting.PORT
    s := fmt.Sprintf("http://localhost:%s/einvoice/common/taxpayer/search/tin", port)
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    res, err := GetR().
        SetContext(ctx).
        SetQueryParam("idType", idType).
        SetQueryParam("idValue", val).
        Get(s)
    r := ""

    if err != nil {
        return r
    }

    if res.StatusCode() != fiber.StatusOK {
        return r
    }

    var md fiber.Map
    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        return r
    }

    if md["tin"] != nil {
        return md["tin"].(string)
    }

    return r
}

func GetDocumentStatus(uuid string) (string, fiber.Map) {
    port := Setting.PORT
    s := fmt.Sprintf("http://localhost:%s/einvoice/documents/%s/details", port, uuid)
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    res, err := GetR().SetContext(ctx).Get(s)
    r := "Submitted"

    if err != nil {
        return r, nil
    }

    if res.StatusCode() != fiber.StatusOK {
        return r, nil
    }

    var md fiber.Map
    err = json.Unmarshal(res.Body(), &md)
    if err != nil {
        return r, nil
    }

    if md["status"] != nil {
        r = md["status"].(string)
    }

    return r, md
}

func TrimXml(s string) string {
    data := strings.ReplaceAll(s, "\r\n", "")
    data = strings.ReplaceAll(data, "\n", "")
    data = strings.ReplaceAll(data, "          ", "")
    data = strings.ReplaceAll(data, "        ", "")
    data = strings.ReplaceAll(data, "      ", "")
    data = strings.ReplaceAll(data, "    ", "")
    data = strings.ReplaceAll(data, "  ", "")
    data = strings.ReplaceAll(data, "<?xml version=\"1.0\" encoding=\"utf-8\"?>", "")
    return data
}

func (v XValidator) Validate(data any) []ErrorResponse {
    validationErrors := []ErrorResponse{}

    errs := validate.Struct(data)
    if errs != nil {
        for _, err := range errs.(validator.ValidationErrors) {
            // In this case data object is actually holding the User struct
            var elem ErrorResponse

            elem.FailedField = err.Field() // Export struct field name
            elem.Tag = err.Tag()           // Export struct tag
            elem.Value = err.Value()       // Export field value
            elem.Error = true

            validationErrors = append(validationErrors, elem)
        }
    }

    return validationErrors
}

func TestCert() (string, bool) {
    s := ""
    success := true
    certname := Setting.CERT_NAME
    certpass := Setting.CERT_PASS
    cert := chilkat.NewCert()
    success = cert.LoadPfxFile(certname, certpass)
    if success != true {
        Logger.Error().Msg(cert.LastErrorText())
        cert.DisposeCert()
        s = cert.LastErrorText()
    }

    return s, success
}

func GetBase64(s string) string {
    r := b64.StdEncoding.EncodeToString([]byte(s))
    return r
}

func GetSHA256(s string) string {
    h := sha256.New()
    h.Write([]byte(s))
    bs := h.Sum(nil)
    r := fmt.Sprintf("%x", bs)
    return r
}

func GetSignature(s string) string {
    success := true
    ss := TrimXml(s)
    xmlToSign := chilkat.NewXml()
    success = xmlToSign.LoadXml(ss)
    if success == false {
        Logger.Error().Msg("Failed to load the XML to be signed.")
        xmlToSign.DisposeXml()
        return s
    }

    gen := chilkat.NewXmlDSigGen()
    // ------------------------------------------------------------------------------------------------
    // This behavior is required for the peculiarities of the MyInvois implementation.
    // It requires Chilkat 10.0.0 or later.
    gen.SetBehaviors("MyInvois")
    // ------------------------------------------------------------------------------------------------

    gen.SetSigLocation("Invoice|ext:UBLExtensions|ext:UBLExtension|ext:ExtensionContent|sig:UBLDocumentSignatures|sac:SignatureInformation")
    gen.SetSigLocationMod(0)
    gen.SetSigId("signature")
    gen.SetSigNamespacePrefix("ds")
    gen.SetSigNamespaceUri("http://www.w3.org/2000/09/xmldsig#")
    gen.SetSignedInfoCanonAlg("C14N_11")
    gen.SetSignedInfoDigestMethod("sha256")

    // Create an Object to be added to the Signature.
    object1 := chilkat.NewXml()
    object1.SetTag("xades:QualifyingProperties")
    object1.AddAttribute("xmlns:xades", "http://uri.etsi.org/01903/v1.3.2#")
    object1.AddAttribute("Target", "signature")
    object1.UpdateAttrAt("xades:SignedProperties", true, "Id", "id-xades-signed-props")
    object1.UpdateChildContent("xades:SignedProperties|xades:SignedSignatureProperties|xades:SigningTime", "TO BE GENERATED BY CHILKAT")
    object1.UpdateAttrAt("xades:SignedProperties|xades:SignedSignatureProperties|xades:SigningCertificate|xades:Cert|xades:CertDigest|ds:DigestMethod", true, "Algorithm", "http://www.w3.org/2001/04/xmlenc#sha256")
    object1.UpdateChildContent("xades:SignedProperties|xades:SignedSignatureProperties|xades:SigningCertificate|xades:Cert|xades:CertDigest|ds:DigestValue", "TO BE GENERATED BY CHILKAT")
    object1.UpdateChildContent("xades:SignedProperties|xades:SignedSignatureProperties|xades:SigningCertificate|xades:Cert|xades:IssuerSerial|ds:X509IssuerName", "TO BE GENERATED BY CHILKAT")
    object1.UpdateChildContent("xades:SignedProperties|xades:SignedSignatureProperties|xades:SigningCertificate|xades:Cert|xades:IssuerSerial|ds:X509SerialNumber", "TO BE GENERATED BY CHILKAT")

    gen.AddObject("", *object1.GetXml(), "", "")

    // -------- Reference 1 --------
    xml1 := chilkat.NewXml()
    xml1.SetTag("ds:Transforms")
    xml1.UpdateAttrAt("ds:Transform", true, "Algorithm", "http://www.w3.org/TR/1999/REC-xpath-19991116")
    xml1.UpdateChildContent("ds:Transform|ds:XPath", "not(//ancestor-or-self::ext:UBLExtensions)")
    xml1.UpdateAttrAt("ds:Transform[1]", true, "Algorithm", "http://www.w3.org/TR/1999/REC-xpath-19991116")
    xml1.UpdateChildContent("ds:Transform[1]|ds:XPath", "not(//ancestor-or-self::cac:Signature)")
    xml1.UpdateAttrAt("ds:Transform[2]", true, "Algorithm", "http://www.w3.org/2006/12/xml-c14n11")

    gen.AddSameDocRef2("", "sha256", xml1, "")
    gen.SetRefIdAttr("", "id-doc-signed-data")

    // -------- Reference 2 --------
    gen.AddObjectRef("id-xades-signed-props", "sha256", "", "", "http://www.w3.org/2000/09/xmldsig#SignatureProperties")

    // Provide a certificate + private key. (PFX password is test123)
    certname := Setting.CERT_NAME
    certpass := Setting.CERT_PASS
    cert := chilkat.NewCert()
    success = cert.LoadPfxFile(certname, certpass)
    if success != true {
        Logger.Error().Msg(cert.LastErrorText())
        xmlToSign.DisposeXml()
        gen.DisposeXmlDSigGen()
        object1.DisposeXml()
        xml1.DisposeXml()
        cert.DisposeCert()
        return ss
    }

    gen.SetX509Cert(cert, true)

    gen.SetKeyInfoType("X509Data")
    gen.SetX509Type("Certificate")

    // Load XML to be signed...
    sbXml := chilkat.NewStringBuilder()
    xmlToSign.SetEmitCompact(true)
    xmlToSign.GetXmlSb(sbXml)

    // Sign the XML...
    success = gen.CreateXmlDSigSb(sbXml)
    if success != true {
        Logger.Error().Msg(gen.LastErrorText())
        xmlToSign.DisposeXml()
        gen.DisposeXmlDSigGen()
        object1.DisposeXml()
        xml1.DisposeXml()
        cert.DisposeCert()
        sbXml.DisposeStringBuilder()
        return ss
    }

    sxml := *sbXml.GetAsString()
    sxml = TrimXml(sxml)

    // ----------------------------------------
    // Verify the signatures we just produced...
    verifier := chilkat.NewXmlDSig()
    success = verifier.LoadSignatureSb(sbXml)
    if success != true {
        Logger.Error().Msg(verifier.LastErrorText())
        xmlToSign.DisposeXml()
        gen.DisposeXmlDSigGen()
        object1.DisposeXml()
        xml1.DisposeXml()
        cert.DisposeCert()
        sbXml.DisposeStringBuilder()
        verifier.DisposeXmlDSig()
        return ss
    }

    // ----------------------------------------
    // Make sure to indicate that we are verifying a MyInvois signature
    // This is because MyInvois does things in a non-standard way..
    verifier.SetUncommonOptions("MyInvois")
    // ----------------------------------------

    numSigs := verifier.NumSignatures()
    verifyIdx := 0
    for verifyIdx < numSigs {
        verifier.SetSelector(verifyIdx)
        verified := verifier.VerifySignature(true)
        if verified != true {
            Logger.Error().Msg(verifier.LastErrorText())
            xmlToSign.DisposeXml()
            gen.DisposeXmlDSigGen()
            object1.DisposeXml()
            xml1.DisposeXml()
            cert.DisposeCert()
            sbXml.DisposeStringBuilder()
            verifier.DisposeXmlDSig()
            return ss
        }

        verifyIdx = verifyIdx + 1
    }

    fmt.Println("All signatures were successfully verified.")

    xmlToSign.DisposeXml()
    gen.DisposeXmlDSigGen()
    object1.DisposeXml()
    xml1.DisposeXml()
    cert.DisposeCert()
    sbXml.DisposeStringBuilder()
    verifier.DisposeXmlDSig()

    return sxml
}

func GetQrBase64(uuid string, longId string) (string, error) {
    data := ""
    baseUrl := Setting.BASE_URL
    url := fmt.Sprintf("https://%s/%s/share/%s", baseUrl, uuid, longId)
    pngdata, err := qrcode.Encode(url, qrcode.Medium, 256)
    if err != nil {
        LogError(err)
        return data, err
    }

    data = b64.StdEncoding.EncodeToString(pngdata)
    return data, nil
}

func GetQrImage(s string) ([]byte, error) {
    data, err := b64.StdEncoding.DecodeString(s)
    if err != nil {
        LogError(err)
    }

    return data, err
}

func GetXmlType(typeCode string) string {
    s := INVOICEXML
    switch typeCode {
    case "02":
        s = CNXML
    case "03":
        s = DNXML
    case "04":
        s = REFUNDXML
    }

    return s
}

func GetPager(total int, pageNum int, pageSize int) (int, int, int) {
    mpageSize := pageSize
    mpageNum := pageNum
    v := float64(total) / float64(pageSize)
    totalPages := int(math.Ceil(v))

    if (total < pageSize || pageSize < 1) && total > 0 {
        mpageSize = total
    } else {
        mpageSize = pageSize
    }

    if totalPages < pageNum {
        mpageNum = totalPages
    }

    if pageNum < 1 {
        mpageNum = 1
    }

    lowerBound := (mpageNum - 1) * mpageSize
    upperBound := min(total, mpageNum*mpageSize)

    return totalPages, lowerBound, upperBound
}

func GetErrors(le []error) error {
    var err error
    if len(le) > 0 {
        err = le[0]
    }

    return err
}

func LogError(err error) {
    if strings.Contains(err.Error(), "deadline") {
        return
    }
    
    ex := tracerr.Wrap(err)
    Logger.Err(err).Msg(tracerr.Sprint(ex))
}

func LogInfo(s string) {
    iLogger.Info().Msg(s)
}
