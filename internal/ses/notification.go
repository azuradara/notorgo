package ses

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws/arn"
)

const typeNotification = "Notification"

type notification struct {
	Type             string
	MessageID        string `json:"MessageId"`
	TopicArn         string
	Subject          string
	Message          string
	Timestamp        string
	Token            string
	SubscribeURL     string
	SignatureVersion string
	Signature        string
	SigningCertURL   string
}

func (n notification) checkURL(url string, allowed *regexp.Regexp) error {
	topic, err := arn.Parse(n.TopicArn)
	if err != nil {
		return err
	}

	host := "https://sns." + topic.Region + ".amazonaws.com"
	if topic.Partition == "aws-cn" {
		host += ".cn"
	}

	path, ok := strings.CutPrefix(url, host)
	if !ok || !allowed.MatchString(path) {
		return fmt.Errorf("%w %q", errRefusedURL, url)
	}

	return nil
}

func (n notification) verify(key *rsa.PublicKey) error {
	signature, err := base64.StdEncoding.DecodeString(n.Signature)
	if err != nil {
		return err
	}

	switch n.SignatureVersion {
	case "1":
		sum := sha1.Sum(n.canonical())
		return rsa.VerifyPKCS1v15(key, crypto.SHA1, sum[:], signature)
	case "2":
		sum := sha256.Sum256(n.canonical())
		return rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], signature)
	}

	return fmt.Errorf("unknown signature version %q", n.SignatureVersion)
}

func (n notification) canonical() []byte {
	fields := []string{"Message", n.Message, "MessageId", n.MessageID}
	if n.Type == typeNotification {
		if n.Subject != "" {
			fields = append(fields, "Subject", n.Subject)
		}

		fields = append(fields, "Timestamp", n.Timestamp)
	} else {
		fields = append(fields, "SubscribeURL", n.SubscribeURL, "Timestamp", n.Timestamp, "Token", n.Token)
	}

	fields = append(fields, "TopicArn", n.TopicArn, "Type", n.Type)
	return []byte(strings.Join(fields, "\n") + "\n")
}
