package cron

import (
	"context"
	"einvoice/utils"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/gofiber/fiber/v2"
)

var (
    CronStatus  string
    CronTask    gocron.Scheduler
    port        string
    submit      sync.Mutex
    subValidate sync.Mutex
    m72         sync.Mutex
)

func CatchPanic(funcName string) {
    if err := recover(); err != nil {
        utils.LogInfo(fmt.Sprintf("recovered from panic -%s", funcName))
    }
}

func SetupCron(port string) {
    InitCronSubmit(port)
}

func InitCronSubmit(p string) {
    port = p
    s, _ := gocron.NewScheduler()
    _, _ = s.NewJob(
        gocron.DurationJob(15*time.Minute),
        gocron.NewTask(func() {
            defer CatchPanic("GetToken-GetIntToken")
            GetToken()
            GetIntToken()
        }),
    )
    _, _ = s.NewJob(
        gocron.DurationJob(10*time.Second),
        gocron.NewTask(func() {
            defer CatchPanic("DoInvoiceSubmission")
            DoInvoiceSubmission()
        }),
    )
    _, _ = s.NewJob(
        gocron.DurationJob(3*time.Second),
        gocron.NewTask(func() {
            defer CatchPanic("DoInvoiceSubmissionValidate")
            DoInvoiceSubmissionValidate()
        }),
    )
    _, _ = s.NewJob(
        gocron.DailyJob(
            1,
            gocron.NewAtTimes(
                gocron.NewAtTime(23, 30, 0),
            ),
        ),
        gocron.NewTask(func() {
            defer CatchPanic("DoInvoice72")
            DoInvoice72()
        }),
    )

    CronTask = s
    StartCronSubmit()
}

func StartCronSubmit() {
    CronStatus = "RUNNING"
    CronTask.Start()
}

func StopCronSubmit() {
    if CronTask != nil {
        CronTask.StopJobs()
    }

    CronStatus = "STOP"
}

func ShutdownCron() {
    if CronTask != nil {
        CronTask.Shutdown()
    }
}

func GetToken() {
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoice/login/token", port)
    _, _ = utils.GetR().SetContext(ctx).Get(s)

    /* var mx fiber.Map
       err := json.Unmarshal(body, &mx)
       if err != nil {
           utils.Logger.Err(err).Msg(err.Error())
           return
       }

       if statusCode != fiber.StatusOK {
           utils.ILogger.Info().Msg("no token")
           return
       }

       if mx["access_token"] != nil {
           utils.SetToken(mx["access_token"].(string))
           // utils.ILogger.Info().Msg(utils.Token)
       } else {
           utils.ILogger.Info().Msg("no token")
       } */
}

func GetIntToken() {
    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()
    ls := utils.ClearIntToken()
    for _, k := range ls {
        s := fmt.Sprintf("http://localhost:%s/einvoice/login/%s/token", port, k)
        _, err := utils.GetR().SetContext(ctx).Get(s)
        if err != nil {
            return
        }
    }
}

func DoInvoiceSubmission() {
    submit.Lock()
    defer submit.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
    defer cancel()
    fmt.Println("=== start invoice submit ===")
    s := fmt.Sprintf("http://localhost:%s/einvoice/invoice/submit", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)

    if err != nil {
        fmt.Println("=== end invoice submit ===")
        return
    }

    fmt.Println("=== end invoice submit ===")
}

func DoInvoiceSubmissionValidate() {
    subValidate.Lock()
    defer subValidate.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoice/invoice/submit/doc", port)
    res, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        return
    }

    statusCode := res.StatusCode()
    if statusCode != fiber.StatusNoContent {
        var mx fiber.Map
        err = json.Unmarshal(res.Body(), &mx)
        if err != nil {
            utils.LogError(err)
            return
        }
    }
}

func DoInvoice72() {
    m72.Lock()
    defer m72.Unlock()

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    s := fmt.Sprintf("http://localhost:%s/einvoice/invoice/72hr", port)
    _, err := utils.GetR().SetContext(ctx).Get(s)
    if err != nil {
        return
    }
}
