# The same answers from the app of Windows and that of WSL, and Japanese from PowerShell. Uses temporary data on both sides only.
#   powershell -ExecutionPolicy Bypass -File tests\windows.ps1 -Exe bin\jamlow.exe -Linux /home/me/jamlow/bin/jamlow
#   pwsh       -File tests\windows.ps1 -Exe ... -Linux ... [-Was old\jamlow.exe]    also compares with an earlier version
param([Parameter(Mandatory)][string]$Exe, [Parameter(Mandatory)][string]$Linux, [string]$Was)
$ErrorActionPreference = 'Continue'
[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false)
[Console]::InputEncoding = [Text.UTF8Encoding]::new($false) # 5.1 would send a BOM to the MCP server
$env:WSL_UTF8 = '1'
$Exe = (Resolve-Path $Exe).Path; if ($Was) { $Was = (Resolve-Path $Was).Path }
$tag = 'jamlow-test-' + [guid]::NewGuid().ToString('N').Substring(0, 8)
$tmp = Join-Path $env:TEMP $tag; $null = New-Item -ItemType Directory "$tmp\home\.jamlow", "$tmp\app\.git"
$far = "/tmp/$tag"; $real = $env:USERPROFILE; $script:bad = 0
function Check($name, $ok, $more = '') { if ($ok) { "ok   $name" } else { $script:bad++; "FAIL $name $more" } }
function Utf8($path, $text) { [IO.File]::WriteAllText($path, $text, [Text.UTF8Encoding]::new($false)) }
function Wsl([string]$script) { $f = Join-Path $tmp 'run.sh'; Utf8 $f ($script -replace "`r", ''); $p = (wsl.exe -e wslpath -a ($f -replace '\\', '/')); wsl.exe -e sh $p }
function Win { $script:out = (& $Exe @args 2>&1 | ForEach-Object { "$_" }) -join "`n"; $script:code = $LASTEXITCODE }
function Item($title) { @{ title = $title; kind = 'product'; trouble = '予約した本を確認できない'; rank = '毎日使うため' } | ConvertTo-Json -Compress }
try {
  "PowerShell $($PSVersionTable.PSVersion)"
  $env:USERPROFILE = "$tmp\home"; $env:CLAUDE_PROJECT_DIR = "$tmp\app"
  $link = 'https://claude.ai/artifact/test'
  $data = @{
    items = '{"id":"P-01","version":3,"data":{"title":"髙﨑さんの本の検索","kind":"product","trouble":"本を探せない","rank":"毎日使うため","at":1,"from":[]}}'
    plans = '{"id":"P-01","version":1,"data":{"ask":"本の検索","trouble":"本を探せない","accept":[{"name":"検索","given":"一覧","do":"言葉を入力","see":"一致した本が並ぶ"}],"answers":[{"name":"検索欄","out":"検索できる","said":"検索欄を置く","picture":"<p>検索</p>"}]}}'
  }
  $files = 'items', 'plans', 'answers', 'runs', 'mixes', 'order', 'goals', 'wishes', 'imports' | ForEach-Object { Utf8 "$tmp\$_" "$($data[$_])"; $_ }
  $here = $files | ForEach-Object { "$_=$tmp\$_" }
  $c = wsl.exe -e wslpath -a ($tmp -replace '\\', '/')
  $there = ($files | ForEach-Object { "$_=$far/$_" }) -join ' '
  # What an older version kept: made in WSL, the same file on both sides.
  Utf8 "$tmp\kept.py" @'
import sqlite3, sys
d = sqlite3.connect(sys.argv[1])
d.executescript("""create table relay_events(seq integer primary key, stream text, version integer, kind text, payload text, created_at text);
insert into relay_events values(1,'P-01',1,'CandidateProposed','{"title":"予約の一覧"}','2026-01-01T00:00:00Z');""")
d.close()
'@
  Wsl "mkdir -p $far/home/.jamlow $far/app/.git && cp $(($files | ForEach-Object { "$c/$_" }) -join ' ') $far/ && python3 $c/kept.py $far/home/.jamlow/continuity.sqlite3 && cp $far/home/.jamlow/continuity.sqlite3 $c/home/.jamlow/ && printf '#!/bin/sh\nexec env HOME=$far/home CLAUDE_PROJECT_DIR=$far/app $Linux `"`$@`"\n' > $far/jamlow && chmod +x $far/jamlow"

  Win connect --page $link; Check 'connect' ($code -eq 0) $out
  Wsl "$far/jamlow connect --page $link >/dev/null"
  $list = @('list', '--files') + $here
  Win @list; $a = $out; $b = (Wsl "$far/jamlow list --files $there") -join "`n"
  Check 'same list on both sides' ($code -eq 0 -and $a -eq $b -and $a.Contains('髙﨑さんの本の検索')) "$a / $b"
  if ($Was) { $o = (& $Was @list 2>&1 | ForEach-Object { "$_" }) -join "`n"; Check 'same list as before' ($o -eq $a) "$o / $a" }

  # Japanese from PowerShell
  Item '予約した本の一覧' | Set-Content -Encoding UTF8 "$tmp\i1.json"
  $put = @('propose', '--item', "$tmp\i1.json", '--files') + $here
  Win @put; Check 'UTF8 file' ($code -eq 0 -and $out.Contains('予約した本の一覧') -and $out.Contains('items/P-02')) $out
  Item '返却日の通知' | Out-File "$tmp\日本語の名前.json"
  $put[2] = "$tmp\日本語の名前.json"; Win @put; Check 'Out-File without options, Japanese file name' ($code -eq 0 -and $out.Contains('返却日の通知')) $out
  [IO.File]::WriteAllBytes("$tmp\sjis.json", [Text.Encoding]::GetEncoding('iso-8859-1').GetBytes('{"title":"' + [char]0x93 + [char]0xFA + '"}'))
  $put[2] = "$tmp\sjis.json"; Win @put; Check 'other encoding is refused with a reason' ($code -ne 0 -and $out.Contains('読み取れない文字')) $out
  $OutputEncoding = [Text.ASCIIEncoding]::new(); $put[2] = '-'
  $script:out = (Item '返却日の通知' | & $Exe @put 2>&1 | ForEach-Object { "$_" }) -join "`n"
  Check 'question marks from a pipe are refused' ($LASTEXITCODE -ne 0 -and $out.Contains('読み取れない文字')) $out

  # What an older version kept on this PC is read, and never changed.
  $db = "$tmp\home\.jamlow\continuity.sqlite3"; $was1 = (Get-FileHash $db).Hash
  $import = @('import', '--files') + $here
  Win @import; $a = $out; $b = (Wsl "$far/jamlow import --files $there") -join "`n"
  Check 'import on both sides' ($code -eq 0 -and $a.Contains('予約の一覧') -and $b.Contains('予約の一覧')) "$a / $b"
  Check 'the file of the PC is unchanged' ($was1 -eq (Get-FileHash $db).Hash -and @(Get-ChildItem "$tmp\home\.jamlow").Count -eq 1)

  # A host that speaks MCP to the Windows app
  $ask = @{ jsonrpc = '2.0'; id = 2; method = 'tools/call'; params = @{ name = 'list'; arguments = @{ files = @($files | ForEach-Object { @{ collection = $_; path = "$tmp\$_" } }) } } } | ConvertTo-Json -Compress -Depth 8
  $in = '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}', '{"jsonrpc":"2.0","method":"notifications/initialized"}', $ask
  $psi = [Diagnostics.ProcessStartInfo]::new($Exe, 'mcp'); $psi.UseShellExecute = $false; $psi.RedirectStandardInput = $true; $psi.RedirectStandardOutput = $true; $psi.StandardOutputEncoding = [Text.UTF8Encoding]::new($false)
  $p = [Diagnostics.Process]::Start($psi); $in | ForEach-Object { $p.StandardInput.Write("$_`n") }; $p.StandardInput.Flush()
  $null = $p.StandardOutput.ReadLine(); $answer = $p.StandardOutput.ReadLine(); $p.StandardInput.Close()
  Check 'MCP through the Windows app' ($answer -and $answer.Contains('髙﨑さんの本の検索')) $answer
  Check 'MCP ends with its host' ($p.WaitForExit(10000))
} finally {
  $env:USERPROFILE = $real; $env:CLAUDE_PROJECT_DIR = $null
  wsl.exe -e rm -rf $far; Remove-Item -Recurse -Force $tmp
}
if ($bad) { "$bad failed"; exit 1 }; 'all ok'
