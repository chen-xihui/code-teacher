# Script to start all backend services
Write-Host "Starting all backend services..."

# Start gateway service
Start-Job -Name Gateway -ScriptBlock {
    cd d:/Users/chenxihui/go/code-teacher/backend/gateway
    go run main.go
}

# Start user service
Start-Job -Name UserService -ScriptBlock {
    cd d:/Users/chenxihui/go/code-teacher/backend/user-service
    go run main.go
}

# Start learning path service
Start-Job -Name LearningPathService -ScriptBlock {
    cd d:/Users/chenxihui/go/code-teacher/backend/learning-path-service
    go run main.go
}

# Start knowledge engine service
Start-Job -Name KnowledgeEngineService -ScriptBlock {
    cd d:/Users/chenxihui/go/code-teacher/backend/knowledge-engine-service
    go run main.go
}

# Start practice environment service
Start-Job -Name PracticeEnvironmentService -ScriptBlock {
    cd d:/Users/chenxihui/go/code-teacher/backend/practice-environment-service
    go run main.go
}

Write-Host "All services started in background jobs."
Write-Host "Use 'Get-Job' to check their status."
Write-Host "Use 'Receive-Job -Name <JobName>' to see their output."