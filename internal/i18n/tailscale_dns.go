package i18n

// Translations for Tailscale MagicDNS / Split DNS detection and instant route watching.

func init() {
	for k, v := range jaTailscaleDNS {
		jaTable[k] = v
	}
	for k, v := range hantTailscaleDNS {
		hantTable[k] = v
	}
}

var jaTailscaleDNS = map[string]string{
	"关闭 Tailscale Split DNS 自动分流":                                                                           "Tailscale Split DNS 自動振り分けをオフ",
	"不再自动为 Tailscale 探测到的 Split DNS 域名生成 DNS 分流":                                                            "Tailscale から検出された Split DNS ドメインに自動で DNS 振り分けを生成しません",
	"Tailscale 已开启接管系统 DNS（Use Tailscale DNS / MagicDNS 接管），会导致 TUN 下按域名的分流规则失效。请在 Tailscale 中关闭「Use Tailscale DNS」（或运行 tailscale set --accept-dns=false）；关闭后 Bowel 会继续自动接管 MagicDNS 和 Split DNS 分流": "Tailscale がシステム DNS（Use Tailscale DNS / MagicDNS）を引き継いでいるため、TUN 下のドメイン別ルールが効かなくなります。Tailscale で「Use Tailscale DNS」をオフにするか tailscale set --accept-dns=false を実行してください。オフにしても Bowel が MagicDNS と Split DNS を自動で処理します",
	"Bowel 已经设置了各网络服务的 DNS，但系统仍在用 Tailscale DNS（%s）。请在 Tailscale 中关闭「Use Tailscale DNS」（或运行 tailscale set --accept-dns=false），关闭后 Bowel 会继续自动处理 MagicDNS 和 Split DNS。":             "Bowel は各ネットワークサービスの DNS を設定しましたが、システムはまだ Tailscale DNS（%s）を使っています。Tailscale で「Use Tailscale DNS」をオフにするか tailscale set --accept-dns=false を実行してください。オフにしても Bowel が MagicDNS と Split DNS を自動で処理します。",
	"网卡或路由变化时立即探测，每 20 秒兜底刷新":                                                                                "インターフェースやルートの変化を即座に検出し、20 秒ごとに再確認します",
	"未接管系统 DNS，MagicDNS 由 Bowel 经 Tailscale 网卡解析":                                                           "システム DNS は引き継がれておらず、MagicDNS は Bowel が Tailscale 経由で解決します",
	"已接管系统 DNS，TUN 下按域名分流会失效；请在 Tailscale 关闭「Use Tailscale DNS」（tailscale set --accept-dns=false）":          "システム DNS を引き継いでいるため TUN 下のドメイン別ルールが効きません。Tailscale で「Use Tailscale DNS」をオフにしてください（tailscale set --accept-dns=false）",
	"从 Tailscale 探测到的 Split DNS，已自动生成 DNS 分流":                                                               "Tailscale から検出された Split DNS です。DNS 振り分けを自動生成しています",
	"从 Tailscale 探测到的 Split DNS（自动生成 DNS 分流已关闭）":                                                            "Tailscale から検出された Split DNS です（自動 DNS 振り分けはオフ）",
	"自动生成 Tailscale Split DNS 分流":                                                                           "Tailscale Split DNS の振り分けを自動生成",
	"Tailscale 运行时自动为探测到的 Split DNS 生成 DNS 分流，关闭 Tailscale 后自动撤回；建议在 Tailscale 中关闭「Use Tailscale DNS」以防 TUN 下域名分流失效": "Tailscale の実行中に検出した Split DNS の振り分けを自動生成し、停止時に自動で解除します。TUN 下のドメイン別ルールを保つため Tailscale の「Use Tailscale DNS」はオフにすることを推奨します",
	"已开启 · 已接管系统 DNS（建议关闭）":                                                                                 "オン · システム DNS を引き継ぎ中（オフを推奨）",
	"已接管系统 DNS（建议关闭）":                                                                                       "システム DNS を引き継ぎ中（オフを推奨）",
	"已开启 · 未接管系统 DNS":                                                                                       "オン · システム DNS は未変更",
	"已开启":                                                                                                   "オン",
	"未开启":                                                                                                   "オフ",
	"未知":                                                                                                    "不明",
}

var hantTailscaleDNS = map[string]string{
	"关闭 Tailscale Split DNS 自动分流":                                                                           "關閉 Tailscale Split DNS 自動分流",
	"不再自动为 Tailscale 探测到的 Split DNS 域名生成 DNS 分流":                                                            "不再自動為 Tailscale 偵測到的 Split DNS 網域產生 DNS 分流",
	"Tailscale 已开启接管系统 DNS（Use Tailscale DNS / MagicDNS 接管），会导致 TUN 下按域名的分流规则失效。请在 Tailscale 中关闭「Use Tailscale DNS」（或运行 tailscale set --accept-dns=false）；关闭后 Bowel 会继续自动接管 MagicDNS 和 Split DNS 分流": "Tailscale 已開啟接管系統 DNS（Use Tailscale DNS / MagicDNS 接管），會導致 TUN 下按網域的分流規則失效。請在 Tailscale 中關閉「Use Tailscale DNS」（或執行 tailscale set --accept-dns=false）；關閉後 Bowel 會繼續自動接管 MagicDNS 和 Split DNS 分流",
	"Bowel 已经设置了各网络服务的 DNS，但系统仍在用 Tailscale DNS（%s）。请在 Tailscale 中关闭「Use Tailscale DNS」（或运行 tailscale set --accept-dns=false），关闭后 Bowel 会继续自动处理 MagicDNS 和 Split DNS。":             "Bowel 已經設定了各網路服務的 DNS，但系統仍在用 Tailscale DNS（%s）。請在 Tailscale 中關閉「Use Tailscale DNS」（或執行 tailscale set --accept-dns=false），關閉後 Bowel 會繼續自動處理 MagicDNS 和 Split DNS。",
	"网卡或路由变化时立即探测，每 20 秒兜底刷新":                                                                                "介面卡或路由變化時立即偵測，每 20 秒保底重新整理",
	"未接管系统 DNS，MagicDNS 由 Bowel 经 Tailscale 网卡解析":                                                           "未接管系統 DNS，MagicDNS 由 Bowel 經 Tailscale 介面卡解析",
	"已接管系统 DNS，TUN 下按域名分流会失效；请在 Tailscale 关闭「Use Tailscale DNS」（tailscale set --accept-dns=false）":          "已接管系統 DNS，TUN 下按網域分流會失效；請在 Tailscale 關閉「Use Tailscale DNS」（tailscale set --accept-dns=false）",
	"从 Tailscale 探测到的 Split DNS，已自动生成 DNS 分流":                                                               "從 Tailscale 偵測到的 Split DNS，已自動產生 DNS 分流",
	"从 Tailscale 探测到的 Split DNS（自动生成 DNS 分流已关闭）":                                                            "從 Tailscale 偵測到的 Split DNS（自動產生 DNS 分流已關閉）",
	"自动生成 Tailscale Split DNS 分流":                                                                           "自動產生 Tailscale Split DNS 分流",
	"Tailscale 运行时自动为探测到的 Split DNS 生成 DNS 分流，关闭 Tailscale 后自动撤回；建议在 Tailscale 中关闭「Use Tailscale DNS」以防 TUN 下域名分流失效": "Tailscale 執行時自動為偵測到的 Split DNS 產生 DNS 分流，關閉 Tailscale 後自動撤回；建議在 Tailscale 中關閉「Use Tailscale DNS」以防 TUN 下網域分流失效",
	"已开启 · 已接管系统 DNS（建议关闭）":                                                                                 "已開啟 · 已接管系統 DNS（建議關閉）",
	"已接管系统 DNS（建议关闭）":                                                                                       "已接管系統 DNS（建議關閉）",
	"已开启 · 未接管系统 DNS":                                                                                       "已開啟 · 未接管系統 DNS",
	"已开启":                                                                                                   "已開啟",
	"未开启":                                                                                                   "未開啟",
	"未知":                                                                                                    "未知",
}
