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
