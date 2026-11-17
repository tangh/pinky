# Pinky 個人定製

`personal` 分支在上游 `main` 之上疊加個人功能，只在本機構建使用，不發佈。這份文檔用繁體中文，沿用中國大陸用語。

## 給 Agent 的規則

以下規則優先於 [AGENTS.md](AGENTS.md) 和 [docs/WORKING.md](docs/WORKING.md) 中與之衝突的部分：

- 不發版：不運行 `scripts/release.sh`，不改 `CHANGELOG.md` 和 `CHANGELOG.zh-CN.md`，不打 `v*` 標籤。
- 不向上游推送任何分支。`personal` 只推到自己的 fork。
- 修改已有的個人功能時，改動要併入該功能的提交（`git commit --fixup <提交>`，再 `git rebase -i --autosquash upstream/main`），不要堆零散提交。新功能另起一個提交。
- 新增或修改個人功能時，在同一個提交更新本文檔裡該功能的小節。
- 其他照舊：代碼、註釋、提交信息和 App 文案按 AGENTS.md 和 docs/WORKING.md 的規範寫，App 文案三種語言一起改，提交前運行 `make check`。

## 分支結構

歷史順序是「上游 `main` → 本工作流提交 → 個人功能 1 → … → 個人功能 N」。本工作流提交只包含這份文檔和 AGENTS.md 開頭的一段說明，每項個人功能各佔一個提交。

遠程倉庫的約定：

- `upstream`：上游 `DIYgod/pinky`，只拉取，推送地址設為無效，防止誤推。
- `origin`：自己的 fork，備份 `personal`。

從上游直接克隆的倉庫，首次按下面設置一次（`<帳號>` 換成自己的 GitHub 帳號，先在 GitHub 上 fork）：

```sh
git remote rename origin upstream
git remote set-url --push upstream DISABLED
git remote add origin git@github.com:<帳號>/pinky.git
git config rerere.enabled true
git push -u origin personal
```

`rerere` 會記住解過的衝突，下次 rebase 遇到相同衝突時自動套用。

## 跟進上游

在乾淨的工作區運行：

```sh
git fetch upstream
git switch personal
git rebase upstream/main
```

解衝突時：

- `cmd/pinky/locales/catalog_gen.go` 是生成文件，不手工合併。先解決三個 JSON 文件，再運行 `go tool mygo generate cmd/pinky`，`git add` 後繼續 rebase。
- `cmd/pinky/locales/*.json`：個人文案的鍵都以 `personal` 開頭，集中放在文件開頭的 `"@@locale"` 一行之後。上游在末尾追加或按字母插入新文案，一般碰不到這裡；真衝突時保留上游的全部改動，再把個人條目接回原位。
- 其他文件：保留上游對通用行為的改進，再按下文各功能的「Rebase 時」恢復個人邏輯。`git rerere diff` 可以檢查自動套用的解法。

完成後運行 `make check` 和 `make app`，再按各功能的「驗證」在真機上檢查，最後 `git push --force-with-lease origin personal`。rebase 改寫了歷史，所以推 fork 需要 force；上游的「不 force-push」不受影響。

上游一天發好幾版，隔得越久衝突越多，建議至少每周跟進一次。本機構建的版本號是 `0.0.0-dev`，不會自動更新，不 rebase 就一直停在舊版。

## 公共還是個人

一項改動同時滿足下面四條，才提給上游，否則留在這個分支：

1. 真機驗證過有效。驗證無效的代碼直接刪除，兩邊都不留。
2. 其他用戶裝上就能用，不依賴自己建的快捷指令、明文文件或個人習慣。
3. 符合上游「人在旁邊看著、審批、隨時接管」的立場。
4. 能脫離個人功能單獨成立：PR 描述不提個人功能也能講清楚修了什麼。

拿不準時先留在這裡。以後要提給上游，就從乾淨的 `upstream/main` 開分支提 PR；合併後，下次 rebase 時從個人提交裡去掉那部分。

## 減少衝突的寫法

- 新邏輯放進新文件，上游文件裡只留一行調用、一個字段或一個選項。
- 不在上游文件裡順手重構、改名或調整格式。
- 不改上游的通用行為。必須改時，在該功能的小節寫明改了哪裡、為什麼。
- App 文案的鍵以 `personal` 開頭，集中放在三個 JSON 文件開頭的 `"@@locale"` 一行之後，不要追加在末尾：上游的 `en.json` 正是在末尾追加新文案。

## 個人功能

### iPhone 解鎖與鎖屏

一個提交，包含明文密碼與直接解鎖、本機 Agent 自動解鎖、快捷指令鎖屏和鎖屏後的投屏待命。配置方法見[配置說明](docs/notes/personal-unlock.md)。

**自動解鎖**

- 用戶在 Mac 上的私有明文文件中按設備 ID 分別配置各台 iPhone 的鎖屏密碼。配置文件在源碼倉庫外，密碼只供 Pinky 輸入。MCP 參數、結果、日誌和任務歷史均不包含密碼。
- 已授權的本機 MCP Agent 照常調用 `phone_connect`。取得手機使用權後、返回首屏前，Pinky 確認配置的 iPhone 已鎖屏，就用現有的 iPhone 解鎖流程輸入密碼，無需 Touch ID 或 Mac 密碼。解鎖成功後返回最新畫面。任務傳入 `read_only: true` 時也可解鎖，解鎖後仍執行原有的只讀規則。用戶授予 Agent 的只讀或僅觀看權限、設備只讀設置仍可阻止自動解鎖。
- 任務中途收到 `device_locked` 時，符合條件的 Agent 用原設備、任務名和選項重調 `phone_connect`，復用原任務。首次連接和重連共用同一條解鎖流程。
- 同一台手機依次執行鎖屏檢查和密碼輸入。若一次嘗試被拒絕或結果不確定，當前運行的 Pinky 停止自動輸入，直到確認手機已解鎖。任務錄屏和截圖避開密碼輸入過程。
- 保留上游的 Agent 首次授權、任務使用權、暫停和接管、只讀權限、手機初始化和操作審批。遠程 HTTP Agent、其他手機和虛擬手機沿用上游流程。
- 桌面保留「使用 Touch ID 解鎖」，並提供「直接解鎖」。手機設置和鎖屏卡片區分「保存到鑰匙串」與「保存為明文」，兩份密碼可各自保存或移除，鑰匙串選項排在明文選項前面。直接解鎖與自動解鎖共用明文文件；只替換 App 不會清除該文件。

**鎖屏**

- 只用 Apple「快捷指令」鎖屏。在「設置 › 手機」為某台 iPhone 保存鎖屏快捷指令的名稱後，投屏下方「更多手機控制」才顯示「鎖定手機」。Pinky 按設備 ID 取本機保存的名稱，只在「快捷指令」中運行它，並確認手機已鎖屏。Agent 只可請求鎖屏，無法指定快捷指令名稱、URL 或輸入。
- 不用電源鍵：CoreDevice 的 Power HID 事件在真機上無效，WDA 的 `/wda/lock` 未驗證，兩者都已刪除。除非真機驗證有效，不要加回來。
- 本機 MCP Agent 可在 `phone_release` 中傳入 `lock_screen: true`，鎖定當前任務持有的單台 iPhone 後釋放設備。省略該選項時沿用原來的釋放行為。沒有配置快捷指令或鎖屏失敗時仍釋放任務，並在返回結果中說明。
- 已鎖屏的設備保持鎖屏。任務傳入 `read_only: true` 時仍可在釋放時請求鎖屏。Agent 的只讀或僅觀看授權、設備只讀設置、任務失去設備使用權或用戶接管仍會阻止鎖屏，並回報原因。鎖屏與其他手機操作按設備串行執行，錄屏導出仍走原來的審批流程。
- 鎖屏成功後，CoreDevice 立即停止手機端投屏。桌面手機頁保留靜態鎖屏提示，待命期間不重開直播。設備仍在線。直接解鎖或新任務會按需恢復輸入所需的視頻流，解鎖後恢復預覽。

**改動的通用行為**

以下三處不只影響個人功能，是待命和自動解鎖需要的。要提給上游，先在原版上復現問題：

- `internal/gateway/streams.go`：正在打開的視頻流也能被取消。
- `internal/driver/ios/device.go`：`live()` 拿到鎖後先檢查 ctx。
- `internal/gateway/gateway.go`：`pollLocks` 在設備有操作進行時跳過這一輪鎖屏檢測。

**Rebase 時**，保留上游對授權、任務使用權、讀屏和 iPhone 驅動的改進。確保首次連接和重連都在取得任務使用權後、讀取首屏前走同一條自動解鎖流程（`firstScreen` 裡的 `unlockOnConnect`）。鎖屏的邏輯都在 `internal/gateway/lockscreen.go`，`Release` 裡只有一行調用。

**驗證**

- 解鎖：首次連接時鎖屏、任務中途鎖屏、已解鎖時重複連接，以及錯誤密碼後重複或並發重連。只讀任務應能自動解鎖且保留只讀規則。缺少配置、遠程 Agent 或用戶僅授予只讀或觀看權限時，走上游的鎖屏流程。
- 鎖屏：沒有配置快捷指令時不顯示「鎖定手機」；配置後桌面鎖屏、帶與不帶 `lock_screen` 的釋放、重複釋放、已鎖的手機、只讀任務，以及鎖屏失敗時是否仍正常結束任務。保持手機頁打開，確認實體屏幕熄滅及投屏圖標消失，再確認下一項任務可連接。

### 允許 Agent 在真機上輸入密碼

一個提交。上游的「允許在手機上輸入密碼」（`rules.yaml` 的 `phone_credentials`）每次輸入都要用戶批准，除非在那個 App 裡選了「始終允許」。這裡在「設置 › 安全」另加一個開關「在手機上輸入密碼時不再詢問」（`rules.yaml` 的 `personal_credentials`），默認關閉，只有用戶能打開，Agent 無法通過 MCP 參數改變。

- 打開後，所有手機（包括真機和虛擬手機）上取消 `credentials` 規則，不詢問：可以往密碼框和驗證碼框打字，可以點 App 自己的密碼鍵盤，焦點不明但屏幕上有密碼框時也照常輸入。
- 關閉時，行為和上游完全一樣，上游的兩個開關照常生效。
- 讀取驗證碼由上游已有的「對智能體隱藏驗證碼」控制，本功能不改。要讓 Agent 自己讀短信驗證碼並填入，兩個開關都要設置。
- 銀行、錢包和密碼管理器 App 的屏蔽不變。
- 給 Agent 的說明（`docs/SKILL.md`、MCP 服務說明、`phone_type` 描述、Pinky 自己的 Agent 的提示詞）改為「用戶在設置裡允許時才輸入，且只輸入任務給的或本次登錄收到的驗證碼，不猜」。

**Rebase 時**，放行判斷都在 `internal/policy/personal_credentials.go` 的 `credentialsAllowedLocked`。上游文件裡只有：`engine.go` 憑證規則的判斷條件和 `presets.go` 的 `CredentialTypingAllowed` 調用它，`file.go` 的 `PersonalCredentials` 字段，以及 UI 的一個字段、一行開關、兩處讀寫設置。上游的測試不需要改。上游若新增其他憑證檢查，也要改為調用 `credentialsAllowedLocked`。給 Agent 的四處說明文字衝突時，保留「本次登錄收到的驗證碼」這一句。

**驗證**：開關關閉時真機上輸入密碼仍被拒絕（`rule: credentials`）；打開後能在真機的登錄頁輸入密碼和驗證碼；關閉「對智能體隱藏驗證碼」後 Agent 能讀到短信裡的驗證碼。
