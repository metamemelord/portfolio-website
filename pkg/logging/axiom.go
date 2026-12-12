package logging

import (
	"context"
	"io"
	"log"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	otellog "go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
)

var provider *sdklog.LoggerProvider

type axiomWriter struct {
	logger otellog.Logger
	source string
}

type axiomExporter struct {
	sdklog.Exporter
	report    *log.Logger
	confirmed sync.Once
}

func init() {
	token := strings.TrimSpace(os.Getenv("AXIOM_LOG_INGEST_TOKEN"))
	if token == "" {
		return
	}

	dataset := strings.TrimSpace(os.Getenv("AXIOM_LOG_INGEST_LOGSPACE"))
	endpoint := strings.TrimSpace(os.Getenv("AXIOM_LOG_INGEST_URL"))
	report := log.New(os.Stderr, "Axiom: ", log.LstdFlags)
	if dataset == "" || endpoint == "" {
		report.Print("set AXIOM_LOG_INGEST_LOGSPACE and AXIOM_LOG_INGEST_URL to forward logs")
		return
	}
	parsed, err := url.Parse(endpoint)
	if err != nil || parsed.Hostname() == "" || parsed.Scheme != "https" || parsed.Path == "" || parsed.Path == "/" {
		report.Print("AXIOM_LOG_INGEST_URL must be the HTTPS URL of the log ingest endpoint")
		return
	}

	exporter, err := otlploghttp.New(context.Background(),
		otlploghttp.WithEndpointURL(endpoint),
		otlploghttp.WithHeaders(map[string]string{
			"Authorization":   "Bearer " + token,
			"X-Axiom-Dataset": dataset,
		}),
		otlploghttp.WithTimeout(5*time.Second),
	)
	if err != nil {
		report.Printf("could not configure log forwarding: %v", err)
		return
	}

	// Export errors go straight to stderr to avoid forwarding them recursively.
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) { report.Print(err) }))
	processor := sdklog.NewBatchProcessor(
		&axiomExporter{Exporter: exporter, report: report},
		sdklog.WithExportInterval(time.Second),
	)
	provider = sdklog.NewLoggerProvider(
		sdklog.WithProcessor(processor),
		sdklog.WithResource(resource.NewSchemaless(attribute.String("service.name", "portfolio-website"))),
	)

	logger := provider.Logger("portfolio-website")
	log.SetOutput(io.MultiWriter(log.Writer(), axiomWriter{logger, "application"}))
	gin.DefaultWriter = io.MultiWriter(gin.DefaultWriter, axiomWriter{logger, "gin"})
	gin.DefaultErrorWriter = io.MultiWriter(gin.DefaultErrorWriter, axiomWriter{logger, "gin_error"})
}

func (w axiomWriter) Write(p []byte) (int, error) {
	var record otellog.Record
	record.SetTimestamp(time.Now().UTC())
	record.SetBody(otellog.StringValue(strings.TrimRight(string(p), "\r\n")))
	record.AddAttributes(otellog.String("source", w.source))
	w.logger.Emit(context.Background(), record)
	return len(p), nil
}

func (e *axiomExporter) Export(ctx context.Context, records []sdklog.Record) error {
	if err := e.Exporter.Export(ctx, records); err != nil {
		return err
	}
	if len(records) > 0 {
		e.confirmed.Do(func() { e.report.Print("first log batch accepted") })
	}
	return nil
}

// Close flushes pending logs until the context expires.
func Close(ctx context.Context) {
	if provider != nil {
		if err := provider.Shutdown(ctx); err != nil {
			otel.Handle(err)
		}
	}
}

func Fatalln(v ...any) {
	log.Println(v...)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	Close(ctx)
	cancel()
	os.Exit(1)
}
