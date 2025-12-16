# Eureka简介 - 练习

## 练习目标
- 了解Eureka的基本概念和核心价值
- 掌握Eureka的核心组件和架构
- 能够区分Eureka Server和Eureka Client的角色和功能

## 一、选择题

### 1. Eureka是由哪个公司开源的服务发现框架？
A) Google
B) Netflix
C) Amazon
D) Microsoft

**答案：B**

### 2. Eureka的核心组件包括哪些？（多选）
A) Eureka Server
B) Eureka Client
C) Eureka Registry
D) Eureka Gateway

**答案：AB**

### 3. Eureka的主要功能是什么？
A) 服务发现和注册
B) 负载均衡
C) 熔断降级
D) 配置管理

**答案：A**

## 二、填空题

### 1. Eureka Server的主要功能是__________和__________服务实例。

**答案：注册、管理**

### 2. Eureka Client向Eureka Server发送__________以报告健康状态。

**答案：心跳**

### 3. 服务消费者通过__________从Eureka Server获取可用服务列表。

**答案：服务发现**

## 三、简答题

### 1. 请简述Eureka的核心价值和解决的主要问题。

**答案：**
Eureka的核心价值在于解决微服务架构中的服务发现问题。在分布式系统中，服务之间需要相互调用，但服务实例的数量和位置可能动态变化。Eureka提供了一个集中式的服务注册中心，使得服务能够：
- 自动注册：服务启动时自动向注册中心注册
- 健康检查：定期向注册中心发送心跳，报告健康状态
- 服务发现：其他服务可以从注册中心获取可用服务列表

通过这些功能，Eureka提高了系统的弹性和可靠性，简化了服务之间的通信和协作。

### 2. 请描述Eureka的基本架构和工作流程。

**答案：**
Eureka的基本架构包括：
- Eureka Server：服务注册中心，负责管理所有注册的服务实例
- Eureka Client：服务实例，包括服务提供者和服务消费者

工作流程：
1. 服务提供者（Eureka Client）启动后，向Eureka Server注册自己的信息
2. 服务提供者定期向Eureka Server发送心跳，报告健康状态
3. 服务消费者（Eureka Client）从Eureka Server获取可用服务列表
4. 服务消费者根据服务列表选择一个服务实例进行调用
5. 如果服务提供者长时间未发送心跳，Eureka Server会将其从服务列表中移除

## 四、实践题

### 1. 请画出Eureka的基本架构图

**答案：**
```mermaid
graph TD
    A[服务提供者<br>Eureka Client] -->|注册| B[Eureka Server]<br>注册中心
    B -->|存储| C[服务注册表]
    D[服务消费者<br>Eureka Client] -->|查询| B
    B -->|返回| D
    A -->|心跳| B
```
