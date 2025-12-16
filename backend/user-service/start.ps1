# 启动用户服务的PowerShell脚本
Write-Host "Starting User Service..."

# 启动用户服务
cd d:/Users/chenxihui/go/code-teacher/backend/user-service
& go run main.go

# 检查退出码
if ($LASTEXITCODE -ne 0) {
    Write-Host "User Service exited with error code: $LASTEXITCODE"
}
