package config

import (
	"errors"
	"net"
	"net/url"
	"regexp"
	"strings"
)

const (
	TransportPostgres = "postgres"
	TransportSQS      = "sqs"
)

type SQSConfig struct {
	Transport       string `env:"GENERATION_QUEUE_TRANSPORT" envDefault:"postgres"`
	Region          string `env:"GENERATION_SQS_REGION" envDefault:"us-east-1"`
	QueueURL        string `env:"GENERATION_SQS_QUEUE_URL"`
	ResultQueueURL  string `env:"SQS_RESULT_QUEUE_URL"`
	Endpoint        string `env:"GENERATION_SQS_ENDPOINT"`
	CAFile          string `env:"GENERATION_SQS_CA_FILE"`
	CredentialsFile string `env:"GENERATION_SQS_CREDENTIALS_FILE"`
}

func (c *SQSConfig) normalize() {
	c.Transport = strings.ToLower(strings.TrimSpace(c.Transport))
	c.Region = strings.TrimSpace(c.Region)
	c.QueueURL = strings.TrimSpace(c.QueueURL)
	c.ResultQueueURL = strings.TrimSpace(c.ResultQueueURL)
	c.Endpoint = strings.TrimRight(strings.TrimSpace(c.Endpoint), "/")
	c.CAFile = strings.TrimSpace(c.CAFile)
	c.CredentialsFile = strings.TrimSpace(c.CredentialsFile)
}

var awsRegionPattern = regexp.MustCompile(`^[a-z][a-z0-9-]+[0-9]$`)

func (c SQSConfig) Validate() error {
	switch c.Transport {
	case TransportPostgres:
		return nil
	case TransportSQS:
	default:
		return errors.New("GENERATION_QUEUE_TRANSPORT must be postgres or sqs")
	}
	if !awsRegionPattern.MatchString(c.Region) {
		return errors.New("GENERATION_SQS_REGION must be an AWS region identifier")
	}
	queue := sqsHTTPSURL(c.QueueURL)
	if queue == nil || strings.Trim(queue.Path, "/") == "" || strings.HasSuffix(strings.TrimRight(queue.Path, "/"), ".fifo") {
		return errors.New("GENERATION_SQS_QUEUE_URL must be an HTTPS URL for a Standard queue")
	}
	if c.Endpoint != "" {
		endpoint := sqsHTTPSURL(c.Endpoint)
		if endpoint == nil || (endpoint.Path != "" && endpoint.Path != "/") ||
			(!strings.EqualFold(endpoint.Hostname(), "localhost") && !net.ParseIP(endpoint.Hostname()).IsLoopback()) {
			return errors.New("GENERATION_SQS_ENDPOINT must be a loopback HTTPS origin")
		}
		if !strings.EqualFold(queue.Host, endpoint.Host) {
			return errors.New("GENERATION_SQS_QUEUE_URL must use the local emulator origin")
		}
		if c.CAFile == "" {
			return errors.New("GENERATION_SQS_CA_FILE is required for the local emulator")
		}
		return nil
	}
	if c.CAFile != "" || c.CredentialsFile != "" {
		return errors.New("local SQS CA and credentials settings require GENERATION_SQS_ENDPOINT")
	}
	host := "sqs." + c.Region
	if queue.Host != host+".amazonaws.com" && queue.Host != host+".amazonaws.com.cn" && queue.Host != host+".api.aws" {
		return errors.New("GENERATION_SQS_QUEUE_URL must point to an AWS SQS endpoint in GENERATION_SQS_REGION")
	}
	return nil
}

func sqsHTTPSURL(value string) *url.URL {
	u, err := url.Parse(value)
	if err != nil || u.Hostname() == "" || u.Scheme != "https" || u.User != nil ||
		u.ForceQuery || u.RawQuery != "" || strings.Contains(value, "#") {
		return nil
	}
	return u
}
