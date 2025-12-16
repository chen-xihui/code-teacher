
import './App.css'
import LearningPathNav from './components/LearningPathNav'
import InteractiveTutorial from './components/InteractiveTutorial'
import PracticeEnvironment from './components/PracticeEnvironment'

interface PathNode {
  id: string;
  title: string;
  description: string;
  isCompleted: boolean;
  isCurrent: boolean;
  type?: 'tutorial' | 'practice'; // 新增：节点类型
  children?: PathNode[];
}

interface TutorialStep {
  id: string;
  title: string;
  content: string;
  codeExample?: string;
  task?: string;
  isCompleted?: boolean;
}

// 实践环境数据接口
interface PracticeEnvironmentData {
  id: string;
  name: string;
  description?: string;
  status: 'running' | 'stopped' | 'creating' | 'error';
  image: string;
  createdAt: string;
  lastAccessed?: string;
  ports: Array<{ containerPort?: number; container?: number; hostPort?: number; host?: number }>;
  volumes?: Array<{ containerPath?: string; container?: string; hostPath?: string; host?: string }>;
  volumeMounts?: Array<{ containerPath?: string; container?: string; hostPath?: string; host?: string }>;
  error?: string;
  errorMessage?: string;
  containerId?: string;
}

function App() {
  // 学习路径数据
  const learningPath: PathNode[] = [
    {
      id: "basics",
      title: "Go语言基础",
      description: "学习Go语言的基本语法和概念",
      isCompleted: true,
      isCurrent: false,
      children: [
        {
          id: "variables",
          title: "变量与常量",
          description: "学习Go语言中的变量和常量定义",
          isCompleted: true,
          isCurrent: false
        },
        {
          id: "control-flow",
          title: "控制流",
          description: "学习条件语句和循环",
          isCompleted: false,
          isCurrent: true
        },
        {
          id: "functions",
          title: "函数",
          description: "学习Go语言中的函数定义和使用",
          isCompleted: false,
          isCurrent: false
        }
      ]
    },
    {
      id: "advanced",
      title: "Go语言进阶",
      description: "学习Go语言的高级特性",
      isCompleted: false,
      isCurrent: false,
      children: [
        {
          id: "concurrency",
          title: "并发编程",
          description: "学习Go语言的goroutine和channel",
          isCompleted: false,
          isCurrent: false
        },
        {
          id: "packages",
          title: "包管理",
          description: "学习Go语言的包和模块系统",
          isCompleted: false,
          isCurrent: false
        }
      ]
    }
  ];

  // 教程数据
  const currentTutorial: TutorialStep[] = [
    {
      id: "step-1",
      title: "条件语句if",
      content: "Go语言中的if语句用于根据条件执行不同的代码块。基本语法如下：\n```go\nif condition {\n    // 条件为true时执行的代码\n} else {\n    // 条件为false时执行的代码\n}\n```",
      codeExample: "package main\n\nimport \"fmt\"\n\nfunc main() {\n    age := 18\n    if age >= 18 {\n        fmt.Println(\"你已成年\")\n    } else {\n        fmt.Println(\"你未成年\")\n    }\n}",
      task: "编写一个程序，判断一个数是正数、负数还是零。",
      isCompleted: false
    },
    {
      id: "step-2",
      title: "循环语句for",
      content: "Go语言中只有for循环，但它有多种形式。基本语法如下：\n```go\nfor initialization; condition; post {\n    // 循环体\n}\n```\n你也可以使用for range循环遍历数组、切片、映射等。",
      codeExample: "package main\n\nimport \"fmt\"\n\nfunc main() {\n    // 传统for循环\n    for i := 0; i < 5; i++ {\n        fmt.Println(i)\n    }\n    \n    // for range循环\n    numbers := []int{1, 2, 3, 4, 5}\n    for index, value := range numbers {\n        fmt.Printf(\"索引: %d, 值: %d\\n\", index, value)\n    }\n}",
      task: "编写一个程序，计算1到100的和。",
      isCompleted: false
    }
  ];

  // 实践环境数据
  const practiceEnvironment: PracticeEnvironmentData = {
    id: "go-practice-1",
    name: "Go语言实践环境",
    description: "一个用于Go语言编程实践的Docker容器环境",
    status: "running",
    image: "golang:1.20",
    createdAt: "2023-11-01T10:00:00Z",
    containerId: "abc123def4567890",
    ports: [
      { containerPort: 8080, hostPort: 8080 }
    ]
  };

  // 处理环境控制
  const handleEnvironmentControl = (status: 'start' | 'stop' | 'restart') => {
    // 这里可以添加实际的环境控制逻辑
    console.log('环境控制:', status);
  };

  // 处理终端命令
  const handleTerminalCommand = (command: string) => {
    console.log('终端命令:', command);
  };

  return (
    <div className="app">
      <header>
        <h1>Go 语言学习平台</h1>
      </header>
      <main>
        {/* 学习路径导航 */}
        <div className="navigation-panel">
          <LearningPathNav nodes={learningPath} onNodeClick={(nodeId) => console.log('选择节点:', nodeId)} />
        </div>

        {/* 教程内容 */}
        <div className="content-panel">
          <InteractiveTutorial 
            tutorial={{id: 'current-tutorial', title: 'Go语言控制流', description: '学习Go语言中的条件语句和循环', steps: currentTutorial}}
            onStepComplete={(stepId) => console.log('完成步骤:', stepId)}
            onTaskSubmit={(stepId, code) => console.log('提交任务:', stepId, code)}
          />
        </div>

        {/* 实践环境 */}
        <div className="practice-panel">
          <PracticeEnvironment
            environment={practiceEnvironment}
            onControl={handleEnvironmentControl}
            onTerminalCommand={handleTerminalCommand}
          />
        </div>
      </main>
    </div>
  )
}

export default App
