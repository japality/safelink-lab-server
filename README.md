# safelink-lab-server

> **SafeLink Guardian** 專用 Lab 探測伺服器 — 純 Go 單一二進位  
> 僅供你在**自己擁有的 VPS** 上驗證 App Captive / TLS 探測，禁止用於未授權網絡。

Companion app: [SafeLink Guardian](https://github.com/japality/safelink-guardian)（若 repo 名稱不同請自行替換）

---

## 一分鐘安裝（VPS）

```bash
curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/install.sh | sudo bash
```

自訂：

```bash
sudo SAFELINK_LAB_MODE=healthy \
     SAFELINK_ALLOW_FROM=你的公網IP \
     SAFELINK_LAB_PUBLIC_URL=http://你的VPS:8080 \
     bash -c "$(curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/install.sh)"
```

## 關閉 / 移除

```bash
curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/uninstall.sh | sudo bash

# 連資料一併刪：
sudo SAFELINK_REMOVE_DATA=1 bash -c "$(curl -fsSL .../uninstall.sh)"
```

或 SSH 後：

```bash
sudo systemctl stop safelink-lab
sudo systemctl disable safelink-lab
```

---

## App 設定

設定 → **Lab 探測 URL**：

```text
http://你的VPS公網IP:8080
```

## 模式

```bash
safelink-lab mode healthy    # generate_204 → 204
safelink-lab mode captive    # generate_204 → 302，Portal 疑似
safelink-lab mode bad_tls    # :8443 自簽 TLS 異常
safelink-lab status
```

---

## 架構（全在 Golang）

| 埠 | 協定 | 用途 |
|----|------|------|
| `:8080` | HTTP | Lab 主端點（App 填這個 URL） |
| `:8443` | HTTPS 自簽 | `bad_tls` 模式 TLS 探測 |

**端點：**

| 路徑 | 說明 |
|------|------|
| `GET /generate_204` | Android Captive 探測 |
| `GET /lab/status` | 模式 JSON |
| `GET /api/captive-portal` | RFC 8908 Capport |
| `GET /portal` | captive 假登入頁 |

- 無第三方 Go 依賴（僅標準庫）
- 靜態頁 `static/*.html` 內嵌 `//go:embed`
- TLS 證書首次啟動自動生成（自簽，非 Let's Encrypt）

---

## 本機開發

```bash
git clone https://github.com/japality/safelink-lab-server.git
cd safelink-lab-server
go build -o safelink-lab .
./safelink-lab serve -data /tmp/sl-data -mode captive
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/generate_204
```

---

## 發布到 GitHub（維護者）

```bash
gh auth login
bash scripts/publish-github.sh
```

---

## 授權

MIT — 防禦驗證用途 only.
