# 单机版Eureka Server - 练习

## 练习目标
- 掌握如何搭建单机版Eureka Server
- 了解Eureka Server的基本配置
- 能够启动并访问Eureka Server控制台

## 一、选择题

### 1. 搭建Eureka Server需要添加哪个依赖？
A) spring-cloud-starter-eureka
B) spring-cloud-starter-netflix-eureka-server
C) spring-cloud-starter-eureka-client
D) spring-cloud-starter-netflix-eureka-client

**答案：B**

### 2. 在Spring Boot应用中，如何启用Eureka Server功能？
A) @EnableEurekaClient注解
B) @EnableDiscoveryClient注解
C) @EnableEurekaServer注解
D) @EnableConfigServer注解

**答案：C**

### 3. 单机版Eureka Server默认的控制台访问地址是什么？
A) http://localhost:8761
B) http://localhost:8080
C) http://localhost:8848
D) http://localhost:9000

**答案：A**

## 二、填空题

### 1. 在application.yml中，设置`eureka.client.register-with-eureka=false`的目的是__________。

**答案：禁止Eureka Server将自己注册为服务实例**

### 2. 设置`eureka.client.fetch-registry=false`的目的是__________。

**答案：禁止Eureka Server从其他注册中心获取服务列表**

### 3. Eureka Server的默认端口是__________。

**答案：8761**

## 三、简答题

### 1. 请简述搭建单机版Eureka Server的步骤。

**答案：**
搭建单机版Eureka Server的步骤如下：
1. 创建一个Spring Boot项目
2. 添加`spring-cloud-starter-netflix-eureka-server`依赖
3. 在启动类上添加`@EnableEurekaServer`注解
4. 在application.yml中配置Eureka Server参数
5. 启动应用，访问Eureka控制台

### 2. 为什么单机版Eureka Server需要设置`register-with-eureka=false`和`fetch-registry=false`？

**答案：**
因为在单机版部署模式下，Eureka Server不需要将自己注册到其他Eureka Server，也不需要从其他Eureka Server获取服务列表。这两个配置项设置为false可以避免不必要的网络请求和资源消耗。

## 四、实践题

### 1. 请编写搭建单机版Eureka Server的完整步骤和配置

**答案：**

#### 步骤1：创建Spring Boot项目
使用Spring Initializr创建一个新的Spring Boot项目，选择合适的Java版本。

#### 步骤2：添加依赖
在pom.xml中添加Eureka Server依赖：
```xml
<dependencies>
    <dependency>
        <groupId>org.springframework.cloud</groupId>
        <artifactId>spring-cloud-starter-netflix-eureka-server</artifactId>
    </dependency>
    <dependency>
        <groupId>org.springframework.boot</groupId>
        <artifactId>spring-boot-starter-web</artifactId>
    </dependency>
</dependencies>
```

#### 步骤3：启用Eureka Server
在启动类上添加`@EnableEurekaServer`注解：
```java
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.cloud.netflix.eureka.server.EnableEurekaServer;

@SpringBootApplication
@EnableEurekaServer
public class EurekaServerApplication {
    public static void main(String[] args) {
        SpringApplication.run(EurekaServerApplication.class, args);
    }
}
```

#### 步骤4：配置Eureka Server
在application.yml中添加配置：
```yaml
spring:
  application:
    name: eureka-server

server:
  port: 8761

eureka:
  client:
    register-with-eureka: false
    fetch-registry: false
  server:
    enable-self-preservation: true
```

#### 步骤5：启动应用并验证
启动Spring Boot应用，访问http://localhost:8761，应该能够看到Eureka Server的控制台界面。

### 2. 请解释以下Eureka Server配置的含义：
```yaml
eureka:
  server:
    enable-self-preservation: true
    eviction-interval-timer-in-ms: 30000
```

**答案：**
- `enable-self-preservation: true`：启用自我保护机制，当Eureka Server检测到大量服务实例在短时间内消失时，会进入自我保护模式，不再删除这些服务实例
- `eviction-interval-timer-in-ms: 30000`：设置服务实例清理间隔时间，单位为毫秒，默认为30秒

自我保护机制是Eureka的一个重要特性，它可以防止网络分区等问题导致的服务实例误删除，提高系统的稳定性。
