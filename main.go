package main

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/cert-manager/cert-manager/pkg/acme/webhook/apis/acme/v1alpha1"
	"github.com/cert-manager/cert-manager/pkg/acme/webhook/cmd"
	extapi "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/client-go/rest"
	"k8s.io/klog/v2"
)

type customDNSProviderSolver struct {
	httpClient *http.Client
}

type customDNSProviderConfig struct {
	// Change the two fields below according to the format of the configuration
	// to be decoded.
	// These fields will be set by users in the
	// `issuer.spec.acme.dns01.providers.webhook.config` field.

	//Email           string `json:"email"`
	//APIKeySecretRef v1alpha1.SecretKeySelector `json:"apiKeySecretRef"`
	Namespace string
	Token     string
}

func main() {
	groupName := "acme.dns.sotoon.ir"
	cmd.RunWebhookServer(groupName, &customDNSProviderSolver{})
}

func (c *customDNSProviderSolver) Name() string {
	return "sotoon-acme"
}

func (c *customDNSProviderSolver) Present(ch *v1alpha1.ChallengeRequest) error {
	cfg, err := loadConfig(ch.Config)
	if err != nil {
		return err
	}

	patches := []JSONPatchOperation{
		{
			Op:   "add",
			Path: "/spec/records/_acme-challenge",
			Value: []TXTRecord{
				{
					TXT: ch.Key,
					TTL: 100,
				},
			},
		},
	}
	jsonData, _ := json.Marshal(patches)
	klog.Infof("Request body: %s", string(jsonData))
	zone := strings.TrimSuffix(ch.ResolvedZone, ".")
	if zone == "dolphinai.ir" {
		zone = "dolphinai-ir"
	}
	url := fmt.Sprintf(
		"https://api.delivery.sotoon.ir:6443/apis/delivery.cafebazaar.cloud/v1beta1/namespaces/%s/domainzones/%s",
		cfg.Namespace,
		zone,
	)
	klog.Infof("url is: %s", url)
	req, err := http.NewRequest("PATCH", url, bytes.NewBuffer(jsonData))
	if err != nil {
		klog.Errorf("Error on creating http patch request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json-patch+json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cfg.Token))

	res, err := c.httpClient.Do(req)
	if err != nil {
		klog.Errorf("Error on doing http patch request: %v", err)
		return err
	}
	defer res.Body.Close()

	resBodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		klog.Errorf("Error reading response body: %v", err)
		return err
	}

	klog.Infof("Response code: %d, body: %s", res.StatusCode, string(resBodyBytes))
	return nil
}

func (c *customDNSProviderSolver) CleanUp(ch *v1alpha1.ChallengeRequest) error {
	cfg, err := loadConfig(ch.Config)
	if err != nil {
		return err
	}
	patches := []JSONPatchOperation{
		{
			Op:   "remove",
			Path: "/spec/records/_acme-challenge",
		},
	}
	jsonData, _ := json.Marshal(patches)
	klog.Infof("Request body: %s", string(jsonData))
	zone := strings.TrimSuffix(ch.ResolvedZone, ".")
	url := fmt.Sprintf(
		"https://api.delivery.sotoon.ir:6443/apis/delivery.cafebazaar.cloud/v1beta1/namespaces/%s/domainzones/%s",
		cfg.Namespace,
		zone,
	)
	klog.Infof("url is: %s", url)
	req, err := http.NewRequest("PATCH", url, bytes.NewBuffer(jsonData))
	if err != nil {
		klog.Errorf("Error on creating http patch request for clean: %v", err)
	}
	req.Header.Set("Content-Type", "application/json-patch+json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cfg.Token))

	res, err := c.httpClient.Do(req)
	if err != nil {
		klog.Errorf("Error on doing http patch request for clean: %v", err)
		return err
	}
	defer res.Body.Close()

	resBodyBytes, err := io.ReadAll(res.Body)
	if err != nil {
		klog.Errorf("Error reading cleaning phase response body: %v", err)
		return err
	}

	klog.Infof("Response code cleaning phase: %d, body: %s", res.StatusCode, string(resBodyBytes))
	return nil
}

func (c *customDNSProviderSolver) Initialize(kubeClientConfig *rest.Config, stopCh <-chan struct{}) error {
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}
	c.httpClient = httpClient
	return nil
}

// loadConfig is a small helper function that decodes JSON configuration into
// the typed config struct.
func loadConfig(cfgJSON *extapi.JSON) (customDNSProviderConfig, error) {
	cfg := customDNSProviderConfig{}
	// handle the 'base case' where no configuration has been provided
	if cfgJSON == nil {
		return cfg, nil
	}
	if err := json.Unmarshal(cfgJSON.Raw, &cfg); err != nil {
		return cfg, fmt.Errorf("error decoding solver config: %v", err)
	}

	return cfg, nil
}
