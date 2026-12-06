package cmd

import (
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/hamidrezaesh/ffd/internal/config"
	"github.com/hamidrezaesh/ffd/internal/engine"
	"github.com/hamidrezaesh/ffd/internal/formatter"
	"github.com/hamidrezaesh/ffd/internal/scheduler"
	"github.com/hamidrezaesh/ffd/internal/tools"
	"github.com/hamidrezaesh/ffd/version"
	"github.com/spf13/cobra"
)

func downloadUrl(req engine.Request, cfg config.Config) error {
	var useProtocol int
	var duration time.Duration
	var minFileSizeToTest int64

	switch protocol {
	case "auto":
		useProtocol = 0
	case "http1":
		useProtocol = 1
	case "http2":
		useProtocol = 2
	case "http3":
		useProtocol = 3
	default:
		return fmt.Errorf("unsupported protocol: %s", protocol)
	}

	// Get proxy server.
	var proxyServer *url.URL
	var err error

	if downloadProxyServerString != "" {
		proxyServer, err = url.Parse(downloadProxyServerString)
		if err != nil {
			fmt.Printf("\r\033[K[debug:proxy]Download failed: %v\n", err)
			return err
		}
	}

	if cfg.MinFileSizeToTest == 0 {
		minFileSizeToTest = cfg.DefaultMinFileSizeToTest
	} else {
		minFileSizeToTest = cfg.MinFileSizeToTest
	}

	startTime := time.Now()

	// Start download.
	result, err := engine.Download(
		req,
		maxRetries,
		maxWorkers,
		maxChunks,
		useProtocol,
		proxyServer,
		overwrite,
		minFileSizeToTest,
	)
	if err != nil {
		fmt.Printf("\r\033[K[debug:engine]Download failed: %v\n", err)
		return err
	}

	fmt.Println("Downloading...")

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	first := true

	for {
		select {
		case <-ticker.C:
			progress := result.Progress.Info()

			if first {
				fmt.Printf(
					"%s\t%.2f%%\n%s left - %s / %s | %s/s",
					result.Filename,
					progress.Percent,
					progress.TimeLeft,
					formatter.Bytes(progress.Downloaded),
					formatter.Bytes(progress.Total),
					formatter.Bytes(progress.Speed),
				)
				first = false
				continue
			}

			fmt.Printf(
				"\033[1A\r\033[K%s\t%.2f%%\n\033[K%s left - %s / %s | %s/s",
				result.Filename,
				progress.Percent,
				progress.TimeLeft,
				formatter.Bytes(progress.Downloaded),
				formatter.Bytes(progress.Total),
				formatter.Bytes(progress.Speed),
			)

		case err := <-result.Done:
			if err != nil {
				fmt.Printf("\n\033[[debug:here]KDownload failed: %v\n", err)
				return err
			}

			elapsed := time.Since(startTime)

			// Learn the minimum test size after the first successful download.
			if cfg.MinFileSizeToTest == 0 && elapsed > 0 {
				speed := float64(result.Metadata.TotalSize) / elapsed.Seconds()

				cfg.MinFileSizeToTest = tools.Clamp(
					int64(speed*10),
					10*1024*1024,
					500*1024*1024,
				)

				if err = config.SetConfig(cfg); err != nil {
					return err
				}
			}

			duration = elapsed.Round(time.Second)

			fmt.Printf(
				"\033[1A\r\033[K%s - 100%%\n\033[KDownload completed in %s\n",
				result.Filename,
				duration,
			)

			return nil
		}
	}
}

var rootCmd = &cobra.Command{
	Use:     "ffd [URL] [OPTIONS]",
	Short:   "Fast, multi-segment data fetcher",
	Version: version.Version,
	Args:    cobra.ArbitraryArgs,

	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Println(commandsHelp)
			return
		}

		// Load config.
		cfg, err := config.GetConfig()
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		// Set headers.
		headers := scheduler.Headers{}

		for _, header := range cfg.Headers {
			headers = append(headers, scheduler.Header{
				Key:   header.Key,
				Value: header.Value,
			})
		}

		for _, value := range requestHeaders {
			parts := strings.SplitN(value, ":", 2)
			if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
				fmt.Printf("Invalid header: %s\n", value)
				return
			}

			headers = append(headers, scheduler.Header{
				Key:   strings.TrimSpace(parts[0]),
				Value: strings.TrimSpace(parts[1]),
			})
		}

		// Create cookie jar.
		jar, err := cookiejar.New(nil)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		// Set cookies from --cookie.
		for _, value := range requestCookies {
			parts := strings.SplitN(value, "=", 2)
			if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
				fmt.Printf("Invalid cookie: %s\n", value)
				return
			}

			cookie := &http.Cookie{
				Name:  strings.TrimSpace(parts[0]),
				Value: strings.TrimSpace(parts[1]),
			}

			for _, rawURL := range args {
				u, err := url.Parse(rawURL)
				if err != nil {
					fmt.Printf("Invalid URL: %s\n", rawURL)
					return
				}

				jar.SetCookies(u, []*http.Cookie{cookie})
			}
		}

		// Load cookies from Netscape cookie file.
		if requestCookieFile != "" {
			cookies, err := parseCookieFile(requestCookieFile)
			if err != nil {
				fmt.Printf("Failed to load cookie file: %v\n", err)
				return
			}

			for _, rawURL := range args {
				u, err := url.Parse(rawURL)
				if err != nil {
					fmt.Printf("Invalid URL: %s\n", rawURL)
					return
				}

				for _, cookie := range cookies {
					jar.SetCookies(u, []*http.Cookie{cookie.Cookie})
				}
			}
		}

		// Countdown
		if wait > 0 {
			for i := wait; i > 0; i-- {
				fmt.Printf(
					"\r\033[KStarting download in %d seconds...",
					i,
				)

				time.Sleep(time.Second)
			}

			fmt.Print("\r\033[K")
		}

		for _, url := range args {
			req := engine.Request{
				URL:      url,
				Path:     path,
				Filename: output,
				Headers:  headers,
				Jar:      jar,
			}

			err := downloadUrl(req, cfg)
			if err != nil {
				fmt.Printf("Error downloading: %v\n", err)
				return
			}
		}
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
