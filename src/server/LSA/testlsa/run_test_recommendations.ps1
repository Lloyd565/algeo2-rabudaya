# PowerShell script untuk menjalankan test rekomendasi buku
# Usage: .\run_test_recommendations.ps1 [options]

param(
    [string]$BookID = "",
    [int]$BookIndex = -1,
    [int]$Top = 10,
    [switch]$List,
    [switch]$Interactive,
    [string]$DataPath = "../../data",
    [string]$PreprocessedPath = "../../data/preprocessed_lsa.json",
    [int]$K = 50
)

# Build command arguments
$args = @()

if ($BookID -ne "") {
    $args += "-book-id=$BookID"
}

if ($BookIndex -ge 0) {
    $args += "-book-index=$BookIndex"
}

if ($Top -ne 10) {
    $args += "-top=$Top"
}

if ($List) {
    $args += "-list"
}

if ($Interactive) {
    $args += "-interactive"
}

if ($DataPath -ne "../../data") {
    $args += "-data=$DataPath"
}

if ($PreprocessedPath -ne "../../data/preprocessed_lsa.json") {
    $args += "-preprocessed=$PreprocessedPath"
}

if ($K -ne 50) {
    $args += "-k=$K"
}

# Get the directory where the script is located
$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path

# Change to the script directory
Set-Location $scriptDir

# Run the Go program
Write-Host "Menjalankan test rekomendasi buku..."
Write-Host "Command: go run test_recommendations.go lsa.go preprocessing.go matrix_utils.go $($args -join ' ')"
Write-Host ""

go run test_recommendations.go lsa.go preprocessing.go matrix_utils.go $args

