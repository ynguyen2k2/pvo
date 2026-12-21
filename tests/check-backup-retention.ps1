[CmdletBinding()]
param(
    [Parameter(Mandatory)] [string] $BackupDirectory,
    [DateTimeOffset] $AsOfUtc = [DateTimeOffset]::UtcNow
)

$ErrorActionPreference = 'Stop'
$directory = Get-Item -LiteralPath $BackupDirectory
if ($directory.PSProvider.Name -ne 'FileSystem' -or !$directory.PSIsContainer) {
    throw 'BackupDirectory must be an existing filesystem directory.'
}

$utc = $AsOfUtc.ToUniversalTime()
$today = $utc.UtcDateTime.Date
$daysSinceMonday = ([int] $today.DayOfWeek + 6) % 7
$thisMonday = $today.AddDays(-$daysSinceMonday)
$earliest = [DateTimeOffset]::new($thisMonday.AddDays(-28))
$format = 'yyyyMMdd''T''HHmmss''Z'''
$options = [Globalization.DateTimeStyles]::AssumeUniversal -bor [Globalization.DateTimeStyles]::AdjustToUniversal
$culture = [Globalization.CultureInfo]::InvariantCulture
$verified = [Collections.Generic.List[DateTimeOffset]]::new()
$rejectedPairs = 0

foreach ($archive in (Get-ChildItem -LiteralPath $directory.FullName -File -Filter 'pvo-*.dump.age')) {
    if ($archive.Name -cnotmatch '^pvo-(\d{8}T\d{6}Z)-\d+\.dump\.age$') { continue }
    $timestamp = [DateTimeOffset]::MinValue
    if (![DateTimeOffset]::TryParseExact($Matches[1], $format, $culture, $options, [ref] $timestamp)) {
        $rejectedPairs++
        continue
    }
    if ($timestamp -lt $earliest) { continue }

    $checksum = Get-Item -LiteralPath ($archive.FullName + '.sha256') -ErrorAction SilentlyContinue
    if ($timestamp -gt $utc -or $archive.Length -eq 0 -or ($archive.Attributes -band [IO.FileAttributes]::ReparsePoint) -or
        !$checksum -or $checksum.PSIsContainer -or $checksum.Length -gt 512 -or
        ($checksum.Attributes -band [IO.FileAttributes]::ReparsePoint)) {
        $rejectedPairs++
        continue
    }
    $line = (Get-Content -LiteralPath $checksum.FullName -Raw)
    if ($line -notmatch '^(?<hash>[0-9a-fA-F]{64})  (?<file>[^\r\n]+)\r?\n?$' -or $Matches.file -cne $archive.Name) {
        $rejectedPairs++
        continue
    }
    if ((Get-FileHash -LiteralPath $archive.FullName -Algorithm SHA256).Hash -ne $Matches.hash) {
        $rejectedPairs++
        continue
    }
    $verified.Add($timestamp)
}

# Use completed UTC periods so a check cannot fail solely because today's job
# has not run yet. A verified archive can cover its day as well as its week.
$missingDays = @(for ($i = 1; $i -le 7; $i++) {
    $day = $today.AddDays(-$i)
    if (!($verified | Where-Object { $_.UtcDateTime.Date -eq $day } | Select-Object -First 1)) {
        $day.ToString('yyyy-MM-dd', $culture)
    }
})
$missingWeeks = @(for ($i = 1; $i -le 4; $i++) {
    $monday = $thisMonday.AddDays(-7 * $i)
    $nextMonday = $monday.AddDays(7)
    if (!($verified | Where-Object { $_.UtcDateTime -ge $monday -and $_.UtcDateTime -lt $nextMonday } | Select-Object -First 1)) {
        $monday.ToString('yyyy-MM-dd', $culture)
    }
})
$latest = $verified | Sort-Object -Descending | Select-Object -First 1
$withinRecoveryPoint = $null -ne $latest -and ($utc - $latest) -le [TimeSpan]::FromHours(24)
$passed = $withinRecoveryPoint -and !$missingDays.Count -and !$missingWeeks.Count
[ordered]@{
    asOfUtc            = $utc.ToString('o')
    latestVerifiedUtc  = if ($null -ne $latest) { $latest.ToString('o') } else { $null }
    verifiedPairs      = $verified.Count
    rejectedPairs      = $rejectedPairs
    withinRecoveryPoint = $withinRecoveryPoint
    missingDailyUtc    = $missingDays
    missingWeeklyUtc   = $missingWeeks
    passed             = $passed
} | ConvertTo-Json
if (!$passed) { exit 1 }
