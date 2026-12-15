param(
    [string]$OutputDir = (Join-Path $PSScriptRoot 'Help')
)
$ErrorActionPreference = 'Stop'
$utf8 = New-Object System.Text.UTF8Encoding($false)
function Escape-Html([string]$s) { [System.Net.WebUtility]::HtmlEncode($s) }
$pages = @(
    [pscustomobject]@{ Source='about.md'; Path='index.html'; Root=''; Nav='О программе' },
    [pscustomobject]@{ Source='modules.md'; Path='Modules/index.html'; Root='../'; Nav='Работа с программой' },
    [pscustomobject]@{ Source='snow.md'; Path='Snow/index.html'; Root='../'; Nav='Снеговые нагрузки' },
    [pscustomobject]@{ Source='normatives.md'; Path='Normatives/index.html'; Root='../'; Nav='Нормативная документация' },
    [pscustomobject]@{ Source='tests.md'; Path='Tests/index.html'; Root='../'; Nav='Контрольные примеры' },
    [pscustomobject]@{ Source='plans.md'; Path='Plans/index.html'; Root='../'; Nav='Планы на следующие версии' }
)
$pages += [pscustomobject]@{ Source='Norms/index.md'; Path='Norms/index.html'; Root='../'; Nav='Неоднозначные положения СП' }
foreach($source in (Get-ChildItem -LiteralPath (Join-Path $PSScriptRoot 'HelpSource\Norms\SP20') -Filter '*.md' -File | Sort-Object Name)) {
    $heading = [IO.File]::ReadAllLines($source.FullName,[Text.Encoding]::UTF8)[0]
    $heading = $heading -replace '^#\s+','' -replace '\s+\{#[a-z0-9-]+\}$',''
    $pages += [pscustomobject]@{ Source=('Norms/SP20/'+$source.Name); Path=('Norms/SP20/'+$source.BaseName+'.html'); Root='../../'; Nav=$heading }
}
$allSections = New-Object System.Collections.Generic.List[object]
foreach ($page in $pages) {
    $lines = [IO.File]::ReadAllLines((Join-Path $PSScriptRoot ('HelpSource\' + $page.Source)), [Text.Encoding]::UTF8)
    if ($page.Source -eq 'tests.md') {
        $lines = @($lines) + @('', '## Краткие названия в выпадающих списках', '', 'Названия ниже формируются из общего каталога, используемого интерфейсом. Для смежных покрытий название соответствует левой кровле.', '')
        $names = @{ parapet='Парапеты'; vault='Однопролётный свод'; flat='Плоское покрытие'; mono='Односкатное покрытие'; gable='Двускатное покрытие'; skylight='Фонари'; cone='Конус'; dome='Сфера'; multi_gable='Многопролётное двускатное'; multi_vault='Многопролётное сводчатое'; shed='Шедовое'; double_step='Два перепада высот (Б.9)'; hanging='Висячее покрытие (Б.10)'; superstructure='Надстройки (Б.14)'; snow_slide='Сползание снега (10.13)'; 'wind/building'='Ветер: здание'; 'wind/free_wall'='Ветер: отдельно стоящая стена'; 'ice/round'='Гололёд: круглый элемент'; 'ice/round_wire'='Гололёд: гибкий провод'; 'ice/surface_small'='Гололёд: малое сечение'; 'ice/surface_study'='Гололёд: ручной коэффициент'; weight='Собственный вес'; temp20='Временные нагрузки'; temp35='Транспортные нагрузки'; cranes='Мостовые краны'; placement='Расстановка кранов' }
        $groups = [ordered]@{}
        foreach ($row in [IO.File]::ReadAllLines((Join-Path $PSScriptRoot 'HelpSource\test_labels.tsv'),[Text.Encoding]::UTF8)) {
            if (!$row.Trim()) { continue }
            $fields=$row.Split([char]9,3)
            if ($fields.Count -ne 3 -or !$names.ContainsKey($fields[0])) { throw "Invalid test label row: $row" }
            if ($fields[0] -in @("double_step","hanging","superstructure","snow_slide")) { continue }
            if (!$groups.Contains($fields[0])) { $groups[$fields[0]]=@() }
            $groups[$fields[0]] += "| Тест $($fields[1]) | $($fields[2]) |"
        }
        foreach ($key in $groups.Keys) {
            $lines += @("### $($names[$key]) {#short-labels-$($key.Replace('/','-').Replace('_','-'))}",'','| Номер | Проверяемое условие |','| --- | --- |') + $groups[$key] + @('| Случайный тест | Новый случайный набор |','')
        }
    }
    $sections = New-Object System.Collections.Generic.List[object]
    $current = $null
    $index = 0
    foreach ($line in $lines) {
        if ($line -match '^(#{1,3})\s+(.+)$') {
            $index++
            $level=$Matches[1].Length; $title=$Matches[2]; $id='s'+$index
            if ($title -match '^(.*?)\s+\{#([a-z0-9-]+)\}$') {$title=$Matches[1]; $id=$Matches[2]}
            $current = [pscustomobject]@{ Id=$id; Level=$level; Title=$title; Lines=(New-Object System.Collections.Generic.List[string]) }
            $sections.Add($current)
        } elseif ($null -ne $current) { $current.Lines.Add($line) }
    }
    if ($sections.Count -eq 0) { throw "No headings in $($page.Source)" }
    $page | Add-Member -NotePropertyName Sections -NotePropertyValue $sections
    foreach ($s in $sections) {
        $allSections.Add([pscustomobject]@{ page=$page.Nav; path=$page.Path; id=$s.Id; title=$s.Title; text=($s.Lines -join ' ') })
    }
}

function Render-Inline([string]$value) {
    $sb=New-Object System.Text.StringBuilder
    $last=0
    foreach($m in [regex]::Matches($value,'(!?)\[([^\]]+)\]\(([^)]+)\)')) {
        $null=$sb.Append((Escape-Html ($value.Substring($last,$m.Index-$last))))
        $url=$m.Groups[3].Value
        if($url -match '^[a-zA-Z][a-zA-Z0-9+.-]*:' -or $url.StartsWith('/') -or $url.Contains('\')) {throw "Nonlocal help link: $url"}
        $label=Escape-Html $m.Groups[2].Value
        $href=Escape-Html $url
        if($m.Groups[1].Value -eq '!') {
            $null=$sb.Append('<figure><img src="'+$href+'" alt="'+$label+'"><figcaption>'+$label+'</figcaption></figure>')
        } else {
            $null=$sb.Append('<a href="'+$href+'">'+$label+'</a>')
        }
        $last=$m.Index+$m.Length
    }
    $null=$sb.Append((Escape-Html ($value.Substring($last))))
    $sb.ToString()
}

function Render-Lines($lines) {
    $sb=New-Object System.Text.StringBuilder
    $i=0
    while ($i -lt $lines.Count) {
        $line=$lines[$i].Trim()
        if (!$line) { $i++; continue }
        if ($line -match '^!\[[^\]]+\]\([^)]+\)$') { $null=$sb.AppendLine((Render-Inline $line)); $i++; continue }
        if ($line.StartsWith('|')) {
            $null=$sb.AppendLine('<div class="table-wrap"><table>')
            $row=0
            while ($i -lt $lines.Count -and $lines[$i].Trim().StartsWith('|')) {
                $cells=$lines[$i].Trim().Trim('|').Split('|')
                $i++
                if ($cells.Count -gt 0 -and @($cells | Where-Object { $_.Trim() -notmatch '^:?-{3,}:?$' }).Count -eq 0) { continue }
                if ($row -eq 0) { $null=$sb.AppendLine('<thead><tr>'); $tag='th' }
                else { if ($row -eq 1) { $null=$sb.AppendLine('<tbody>') }; $null=$sb.AppendLine('<tr>'); $tag='td' }
                foreach($cell in $cells) { $null=$sb.Append("<$tag>"); $null=$sb.Append((Render-Inline $cell.Trim())); $null=$sb.Append("</$tag>") }
                $null=$sb.AppendLine('</tr>')
                if ($row -eq 0) { $null=$sb.AppendLine('</thead>') }
                $row++
            }
            if ($row -gt 1) { $null=$sb.AppendLine('</tbody>') }
            $null=$sb.AppendLine('</table></div>')
            continue
        }
        if ($line.StartsWith('- ')) {
            $null=$sb.AppendLine('<ul>')
            while ($i -lt $lines.Count -and $lines[$i].Trim().StartsWith('- ')) {
                $null=$sb.AppendLine(('<li>'+ (Render-Inline $lines[$i].Trim().Substring(2)) +'</li>'))
                $i++
            }
            $null=$sb.AppendLine('</ul>')
            continue
        }
        $p=New-Object System.Collections.Generic.List[string]
        while ($i -lt $lines.Count) {
            $l=$lines[$i].Trim()
            if (!$l -or $l.StartsWith('|') -or $l.StartsWith('- ') -or $l.StartsWith('![')) { break }
            $p.Add($l); $i++
        }
        $null=$sb.AppendLine(('<p>'+(Render-Inline ($p -join ' '))+'</p>'))
    }
    $sb.ToString()
}
$style=@'
:root{font-family:"Segoe UI",Arial,sans-serif;font-size:16px;color:#222;background:#fff;line-height:1.55}
*{box-sizing:border-box}body{margin:0}a{color:#174e79;text-decoration:none}a:hover{text-decoration:underline}
header{background:#233746;color:white;padding:16px 24px;display:flex;gap:18px;align-items:baseline;flex-wrap:wrap}
header strong{font-size:1.4rem}header span{font-size:.95rem;color:#e2e9ef}
.layout{display:grid;grid-template-columns:280px minmax(0,1fr);max-width:1480px;margin:auto}
aside{background:#f5f7f9;border-right:1px solid #d6dde2;padding:20px 16px;min-height:calc(100vh - 60px)}
aside a{display:block;padding:6px 8px;border-radius:3px;line-height:1.35;font-size:.93rem;overflow-wrap:anywhere}
aside a.active{background:#dce8ef;font-weight:600}aside h2{font-size:1rem;margin:18px 0 8px}
.toc-3{margin-left:14px}input{width:100%;font:inherit;padding:8px;border:1px solid #a7b3be;border-radius:4px}
#results{margin:8px 0}.hit{border-bottom:1px solid #d6dde2;padding:7px 0}.hit small{display:block;color:#52606b;font-size:.82rem;overflow-wrap:anywhere}
main{padding:26px 36px 48px;max-width:1170px;min-width:0}h1{font-size:1.8rem;line-height:1.25;margin:0 0 16px;color:#233746}
h2{font-size:1.35rem;margin-top:34px;border-bottom:1px solid #d6dde2;padding-bottom:6px;color:#233746}
h3{font-size:1.13rem;margin-top:26px;color:#314c62}p{margin:10px 0 14px}ul{padding-left:24px}
.table-wrap{overflow-x:auto;margin:16px 0 24px}table{border-collapse:collapse;width:100%;font-size:.94rem}
th,td{border:1px solid #bbc6cf;padding:9px 11px;text-align:left;vertical-align:top}th{background:#e8eef2;color:#233746}tr:nth-child(even){background:#f9fafb}
figure{margin:18px 0;text-align:center}figure img{display:block;max-width:100%;max-height:460px;width:auto;height:auto;margin:auto;object-fit:contain}figcaption{font-size:.86rem;color:#52606b;margin-top:6px}
footer{border-top:1px solid #d6dde2;padding-top:15px;margin-top:38px;font-size:.87rem;color:#56616a}
@media(max-width:850px){.layout{grid-template-columns:1fr}aside{min-height:0;border-right:0;border-bottom:1px solid #d6dde2}main{padding:20px 16px}header{padding:12px 16px}}
@media print{header{background:white;color:black;padding:0}header span{color:black}aside{display:none}.layout{display:block}main{padding:0;max-width:none}h2,h3{break-after:avoid}tr{break-inside:avoid}table{font-size:10pt}.table-wrap{overflow:visible}}
'@
$js=@'
(function(){
const input=document.getElementById("query"),results=document.getElementById("results");
function search(){
 const q=input.value.trim().toLocaleLowerCase("ru");results.replaceChildren();
 if(!q)return;
 const terms=q.split(/\s+/).filter(Boolean);
 const matches=SEARCH.filter(s=>terms.every(t=>(s.title+" "+s.text).toLocaleLowerCase("ru").includes(t)));
 if(!matches.length){const p=document.createElement("small");p.textContent="Ничего не найдено";results.appendChild(p);return;}
 for(const s of matches.slice(0,30)){
  const d=document.createElement("div");d.className="hit";
  const a=document.createElement("a");a.href=ROOT+s.path+"#"+s.id;a.textContent=s.title;
  const b=document.createElement("small");b.textContent=s.page;
  const c=document.createElement("small");const n=s.text.toLocaleLowerCase("ru").indexOf(terms[0]);const start=Math.max(0,n-45);c.textContent=(start?"…":"")+s.text.slice(start,start+145)+(s.text.length>start+145?"…":"");
  d.append(a,b,c);results.appendChild(d);
 }
}
input.addEventListener("input",search);
})();
'@
$searchJson=ConvertTo-Json -InputObject @($allSections.ToArray()) -Depth 5 -Compress
$searchJson=$searchJson.Replace('<','\u003c').Replace('>','\u003e').Replace('&','\u0026')
foreach($page in $pages) {
    $nav=New-Object System.Text.StringBuilder
    foreach($p in $pages) {
        if($p.Path.StartsWith('Norms/SP20/') -and !$page.Path.StartsWith('Norms/')) { continue }
        $class=if($p.Path -eq $page.Path){'active'}else{''}
        $null=$nav.AppendLine(('<a class="'+$class+'" href="'+$page.Root+$p.Path+'">'+(Escape-Html $p.Nav)+'</a>'))
    }
    $toc=New-Object System.Text.StringBuilder
    $body=New-Object System.Text.StringBuilder
    foreach($s in $page.Sections) {
        $tag='h'+$s.Level
        $null=$body.AppendLine(('<'+$tag+' id="'+$s.Id+'">'+(Escape-Html $s.Title)+'</'+$tag+'>'))
        $null=$body.AppendLine((Render-Lines $s.Lines))
        if($s.Level -gt 1) { $null=$toc.AppendLine(('<a class="toc-'+$s.Level+'" href="#'+$s.Id+'">'+(Escape-Html $s.Title)+'</a>')) }
    }
    $rootJson=ConvertTo-Json -InputObject $page.Root -Compress
    $html=@"
<!doctype html>
<html lang="ru"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Ebala — $($page.Nav)</title><style>$style</style></head>
<body><header><strong>Ebala</strong><span>Справочная система</span></header>
<div class="layout"><aside aria-label="Навигация"><h2>Разделы справки</h2>$nav
<h2>Поиск по справке</h2><input id="query" type="search" placeholder="Например, парапет" aria-label="Поиск по справке"><div id="results" aria-live="polite"></div>
<h2>На этой странице</h2>$toc</aside><main>$body
<footer>Ebala · локальная справка.</footer></main></div>
<script>const ROOT=$rootJson;const SEARCH=$searchJson;$js</script></body></html>
"@
    $dest=Join-Path $OutputDir $page.Path
    [IO.Directory]::CreateDirectory([IO.Path]::GetDirectoryName($dest)) | Out-Null
    [IO.File]::WriteAllText($dest,$html,$utf8)
    Write-Output "Generated: $dest"
}


$defaultHelp=Join-Path $PSScriptRoot 'Help'
if ([IO.Path]::GetFullPath($OutputDir) -ne [IO.Path]::GetFullPath($defaultHelp)) {
    foreach($relative in @('Assets')) {
        $from=Join-Path $defaultHelp $relative
        $to=Join-Path $OutputDir $relative
        if (!(Test-Path $from)) {throw "Missing help resources: $from"}
        [IO.Directory]::CreateDirectory($to) | Out-Null
        Get-ChildItem -LiteralPath $from -File | Copy-Item -Destination $to -Force
    }
}
