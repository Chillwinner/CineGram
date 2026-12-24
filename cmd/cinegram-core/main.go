package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Chillwinner/CineGram/internal/bot"
	"github.com/Chillwinner/CineGram/internal/protocol"
	"github.com/Chillwinner/CineGram/internal/tg"
)

func strField(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func intField(m map[string]any, key string, def int) int {
	if v, ok := m[key].(float64); ok {
		return int(v)
	}
	return def
}

func main() {
	if len(os.Args) < 2 {
		protocol.EmitError("missing action argument")
		os.Exit(1)
	}
	action := os.Args[1]
	cfg := protocol.LoadConfig()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if action == "__hub" {
		if err := tg.RunHub(ctx, cfg); err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		return
	}

	if action == "daemon" {
		if err := bot.New(cfg).Run(ctx); err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		return
	}

	payload := protocol.ReadPayload()
	client := tg.NewSessionClient(cfg)

	switch action {
	case "auth_logout":
		tg.StopHub(cfg)
		res, err := client.AuthLogout(ctx)
		if err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
		protocol.EmitResult(res)
	case "auth_status":
		res, err := client.AuthStatus(ctx)
		if err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
		protocol.EmitResult(res)
	case "auth_qr_login":
		tg.StopHub(cfg)
		if err := client.AuthQRLogin(ctx); err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
	case "auth_2fa_verify":
		res, err := client.Auth2FAVerify(ctx, strField(payload, "password"))
		if err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
		protocol.EmitResult(res)
	case "auth_qr_start":
		res, err := client.AuthQRStart(ctx)
		if err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
		protocol.EmitResult(res)
	case "auth_qr_poll":
		res, err := client.AuthQRPoll(ctx)
		if err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
		protocol.EmitResult(res)
	case "auth_phone_send":
		tg.StopHub(cfg)
		res, err := client.AuthPhoneSend(ctx, strField(payload, "phone"))
		if err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
		protocol.EmitResult(res)
	case "auth_phone_verify":
		res, err := client.AuthPhoneVerify(
			ctx,
			strField(payload, "phone"),
			strField(payload, "code"),
			strField(payload, "password"),
			strField(payload, "phone_code_hash"),
		)
		if err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
		protocol.EmitResult(res)
	case "list_chats":
		force, _ := payload["force_refresh"].(bool)
		if force {
			if handled, err := tg.TryDispatchViaHub(ctx, cfg, action, payload); handled {
				if err != nil {
					protocol.EmitError(err.Error())
					os.Exit(1)
				}
				return
			}
		}
		res, err := client.ListChats(ctx, force)
		if err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
		protocol.EmitResult(res)
	case "list_media":
		if handled, err := tg.TryDispatchViaHub(ctx, cfg, action, payload); handled {
			if err != nil {
				protocol.EmitError(err.Error())
				os.Exit(1)
			}
			return
		}
		res, err := client.ListMedia(
			ctx,
			strField(payload, "chat_id"),
			strField(payload, "media_type"),
			intField(payload, "limit", 36),
			intField(payload, "offset_id", 0),
		)
		if err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
		protocol.EmitResult(res)
	case "download_import":
		if handled, err := tg.TryDispatchViaHub(ctx, cfg, action, payload); handled {
			if err != nil {
				protocol.EmitError(err.Error())
				os.Exit(1)
			}
			return
		}
		var ids []int
		if rawItems, ok := payload["items"].([]any); ok {
			for _, it := range rawItems {
				if mp, okM := it.(map[string]any); okM {
					if mid := intField(mp, "message_id", 0); mid > 0 {
						ids = append(ids, mid)
					}
				}
			}
		}
		if err := client.DownloadAndImport(
			ctx,
			strField(payload, "chat_id"),
			ids,
			intField(payload, "recent_days", 7),
			strField(payload, "media_type"),
		); err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
	case "download_links":
		if handled, err := tg.TryDispatchViaHub(ctx, cfg, action, payload); handled {
			if err != nil {
				protocol.EmitError(err.Error())
				os.Exit(1)
			}
			return
		}
		var links []string
		if rawLinks, ok := payload["links"].([]any); ok {
			for _, it := range rawLinks {
				if s, okS := it.(string); okS && s != "" {
					links = append(links, s)
				}
			}
		}
		if err := client.DownloadLinks(ctx, links); err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
	case "import_export":
		if err := tg.ImportDesktopExport(cfg, strField(payload, "export_dir"), strField(payload, "media_type")); err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
	case "resolve":
		protocol.EmitResult(map[string]any{
			"external_url": strField(payload, "locator"),
			"play_url":     nil,
		})
	case "verify_sources":
		rawItems, _ := payload["items"].([]any)
		items := make([]tg.VerifyItemInput, 0, len(rawItems))
		for _, el := range rawItems {
			m, ok := el.(map[string]any)
			if !ok {
				continue
			}
			aid := strField(m, "asset_id")
			rid := strField(m, "ref_id")
			if aid == "" || rid == "" {
				continue
			}
			items = append(items, tg.VerifyItemInput{
				AssetID: aid,
				RefID:   rid,
				Locator: strField(m, "locator"),
				Name:    strField(m, "name"),
			})
		}
		res, err := client.VerifySources(ctx, items)
		if err != nil {
			protocol.EmitError(err.Error())
			os.Exit(1)
		}
		protocol.EmitResult(res)
	default:
		protocol.EmitError("unsupported action: " + action)
		os.Exit(1)
	}
}
