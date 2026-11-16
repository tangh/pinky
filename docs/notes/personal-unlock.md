# 配置 iPhone 自動解鎖

運行 `make check` 和 `make app`，將個人版安裝到 `/Applications/Pinky.app`，並將本機 MCP 客戶端連到它。Pinky 能看到已配對的 iPhone 後，在「設置 › 手機」或鎖屏卡片輸入鎖屏密碼。選擇「保存為明文」即可啟用直接解鎖和本機 Agent 的自動解鎖。選擇「保存到鑰匙串」時，使用原版的 Touch ID 或 Mac 密碼解鎖流程。可以同時保存兩份，也可以各自移除。每台 iPhone 的明文密碼按設備 ID 分開保存。

鎖屏卡片有「直接解鎖」按鈕時，點擊即使用明文密碼解鎖，無需 Mac 驗證。正常覆蓋或重裝 App 後，明文文件和鑰匙串條目仍在各自的位置。若清除了 Pinky 數據目錄或移除了保存的密碼，需要重新保存。

## 手動配置明文文件

也可以用以下命令查設備 ID，再手動配置文件。

```sh
/Applications/Pinky.app/Contents/MacOS/Pinky devices
```

創建私有配置文件並用編輯器打開：

```sh
pinky_config="$HOME/Library/Application Support/Pinky"
mkdir -p "$pinky_config"
(umask 077 && touch "$pinky_config/unattended-unlock.json")
chmod 600 "$pinky_config/unattended-unlock.json"
open -t "$pinky_config/unattended-unlock.json"
```

按以下格式在本機填寫。密碼要保留引號和開頭的零。

```json
{
  "passcodes": {
    "iPhone 的設備 ID": "iPhone 的鎖屏密碼"
  }
}
```

如果使用 `PINKY_HOME`，把文件放到該目錄的 `config` 子目錄。在手機設置裡移除某台手機的明文密碼即可停用該台的自動解鎖。刪除文件會移除所有明文密碼。舊版只保存一台的文件仍可讀取，下次保存時會轉成新格式。

已授權的本機 Agent 照常調用 `phone_connect`，包括帶 `read_only: true` 的任務。解鎖後，任務仍遵循只讀規則。配置的 iPhone 已鎖屏時，Pinky 會自動輸入密碼並返回最新畫面。任務中途鎖屏時，Agent 用原設備、任務名和選項重連。若手機拒絕密碼，請核對配置並手動解鎖後再繼續。

密碼以明文保存。同一 Mac 用戶下的進程可讀取，備份也可能包含它。請將配置文件留在倉庫和共享目錄之外。iPhone 需要已配對，且當前連接方式支持 Pinky 的解鎖流程。日常使用前，請在自己的 iPhone 上驗證一次。

## 鎖定手機

Pinky 只用快捷指令鎖屏，先配置一次：在 iPhone 的「快捷指令」創建一條只執行「鎖定屏幕」的指令。在 Mac 的 Pinky 打開「設置 › 手機」，找到該 iPhone，在「鎖屏快捷指令」填寫完整名稱並保存。

保存後，投屏下方「⋯」裡會出現「鎖定手機」。本機 MCP Agent 結束單台 iPhone 的任務時，也可以調用 `phone_release` 並傳入 `lock_screen: true`。任務即使帶有 `read_only: true`，也可以在釋放時鎖屏。Pinky 仍會檢查 Agent 授權和設備只讀設置，並在結果中回報是否鎖屏及失敗原因。清空名稱並保存後，「鎖定手機」不再顯示，`lock_screen` 也只會在結果裡說明沒有配置快捷指令。

用 CoreDevice 鎖屏成功後，Pinky 會立即停止手機端投屏，手機頁顯示靜態鎖屏提示。直接解鎖或下一個任務可以恢復使用。iPhone 的「全天候顯示」由 iOS 管理，如需鎖屏後保持全黑，請在 iPhone 的「設置 › 顯示與亮度」中關閉它。
