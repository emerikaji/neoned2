param(
    [string]$InputPath = "stops.txt",
    [string]$OutputPath = "stops.json"
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$rows = Import-Csv -Path $InputPath

$stopsById = @{}

# First pass: collect parent stops (location_type 1 / StopPlace)
foreach ($row in $rows) {
    $isStop = ($row.location_type -eq "1") -or ($row.stop_id -like "*:StopPlace:*")
    if ($isStop -and -not [string]::IsNullOrWhiteSpace($row.stop_id)) {
        $lat = 0.0
        $lon = 0.0
        [void][double]::TryParse($row.stop_lat, [System.Globalization.NumberStyles]::Float, [System.Globalization.CultureInfo]::InvariantCulture, [ref]$lat)
        [void][double]::TryParse($row.stop_lon, [System.Globalization.NumberStyles]::Float, [System.Globalization.CultureInfo]::InvariantCulture, [ref]$lon)

        $stopsById[$row.stop_id] = [ordered]@{
            ID        = $row.stop_id
            Name      = $row.stop_name
            Latitude  = $lat
            Longitude = $lon
            Quays     = [System.Collections.Generic.List[object]]::new()
        }
    }
}

# Second pass: attach child quays (location_type 0 / Quay) to their parent_station
foreach ($row in $rows) {
    $isQuay = ($row.location_type -eq "0") -or ($row.stop_id -like "*:Quay:*")
    if ($isQuay -and -not [string]::IsNullOrWhiteSpace($row.parent_station)) {
        if ($stopsById.ContainsKey($row.parent_station)) {
            $lat = 0.0
            $lon = 0.0
            [void][double]::TryParse($row.stop_lat, [System.Globalization.NumberStyles]::Float, [System.Globalization.CultureInfo]::InvariantCulture, [ref]$lat)
            [void][double]::TryParse($row.stop_lon, [System.Globalization.NumberStyles]::Float, [System.Globalization.CultureInfo]::InvariantCulture, [ref]$lon)

            $quay = [ordered]@{
                ID        = $row.stop_id
                Name      = $row.stop_name
                Latitude  = $lat
                Longitude = $lon
            }
            $stopsById[$row.parent_station].Quays.Add($quay)
        }
    }
}

# Convert dictionary values into a JSON array
$result = @($stopsById.Values)
$result | ConvertTo-Json -Depth 5 | Set-Content -Path $OutputPath

Write-Host "Wrote $($result.Count) stops to $OutputPath"