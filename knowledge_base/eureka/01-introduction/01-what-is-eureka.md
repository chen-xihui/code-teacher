# 什么是Eureka？

Eureka是Netflix开源的服务发现框架，用于构建弹性、可靠的微服务架构。它包含两个核心组件：**Eureka Server**和**Eureka Client**。

## Eureka的核心价值

Eureka解决了微服务架构中的服务发现问题，使得服务能够：

1. **自动注册** - 服务启动时自动向注册中心注册
2. **健康检查** - 定期向注册中心发送心跳，报告健康状态
3. **服务发现** - 其他服务可以从注册中心获取可用服务列表

## Eureka架构

```mermaid
graph TD
    A[服务提供者<br>Eureka Client] -->|注册| B[Eureka Server]<br>注册中心
    B -->|存储| C[服务注册表]
    D[服务消费者<br>Eureka Client] -->|查询| B
    B -->|返回| D
    A -->|心跳| B
```

## 代码示例

```java
// Eureka Client配置示例
@SpringBootApplication
@EnableEurekaClient
public class ServiceApplication {
    public static void main(String[] args) {
        SpringApplication.run(ServiceApplication.class, args);
    }
}
```

## 练习

### 选择题

1. Eureka是哪个公司开源的服务发现框架？
   - A) Google
   - B) Netflix
   - C) Amazon
   - D) Microsoft

2. Eureka的核心组件包括？
   - A) Eureka Server
   - B) Eureka Client
   - C) Eureka Registry
   - D) 以上都是
