@echo off
REM Batch script untuk menjalankan test rekomendasi buku
REM Usage: run_test_recommendations.bat [options]

cd /d "%~dp0"

echo Menjalankan test rekomendasi buku...
echo.

REM Default: run dengan contoh buku pertama
if "%~1"=="" (
    go run test_recommendations.go lsa.go preprocessing.go matrix_utils.go
) else (
    go run test_recommendations.go lsa.go preprocessing.go matrix_utils.go %*
)

pause

