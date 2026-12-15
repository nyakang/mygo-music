param([ValidateSet("arm64","amd64")][string]$Arch="arm64", [string]$ToolsRoot=$env:MYGO_ANDROID_TOOLS)
$ErrorActionPreference="Stop"
Push-Location (Join-Path $PSScriptRoot "..")
try {
    if ($ToolsRoot) {
        $env:ANDROID_HOME=Join-Path $ToolsRoot "sdk"
        $env:ANDROID_NDK_HOME=Join-Path $ToolsRoot "android-ndk-r27d"
        $env:JAVA_HOME=(Get-ChildItem -LiteralPath $ToolsRoot -Directory -Filter "jdk-21*" | Select-Object -First 1).FullName
        $env:Path="$env:JAVA_HOME\bin;$ToolsRoot\node_modules\@oven\bun-windows-x64\bin;$env:Path"
    }
    go tool mygo build -platform "android/$Arch"
    if ($LASTEXITCODE) { throw "Android build failed" }
    foreach ($ext in "apk","aab") {
        $source=Get-ChildItem build/android -Filter "mygo-music-0*.$ext" | Sort-Object LastWriteTime -Descending | Select-Object -First 1
        Copy-Item -LiteralPath $source.FullName -Destination "build/android/MyGo-Music-Android-$Arch.$ext"
    }
} finally { Pop-Location }
