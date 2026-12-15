@echo off
chcp 65001 >nul
title Ogrenci Takip Sistemi
cd /d "%~dp0"

where node >nul 2>nul
if errorlevel 1 (
  echo Node.js bulunamadi. Lutfen https://nodejs.org adresinden Node.js 24 veya uzerini kurun.
  pause
  exit /b 1
)

if not exist node_modules (
  echo Bagimliliklar yukleniyor, lutfen bekleyin...
  call npm install
  if errorlevel 1 goto hata
)

if not exist .next\BUILD_ID (
  echo Uygulama derleniyor, bu birkac dakika surebilir...
  call npm run build
  if errorlevel 1 goto hata
)

echo.
echo Uygulama baslatiliyor: http://localhost:3000
echo Kapatmak icin bu pencereyi kapatin.
start "" /min cmd /c "timeout /t 4 >nul & start http://localhost:3000"
call npm run start
goto son

:hata
echo.
echo Bir hata olustu. Yukaridaki mesaji kontrol edin.

:son
pause
