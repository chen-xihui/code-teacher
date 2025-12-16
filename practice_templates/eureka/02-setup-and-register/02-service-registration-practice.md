# 服务注册与发现 - 练习

## 练习目标
- 掌握如何将服务注册到Eureka Server
- 了解Eureka Client的基本配置
- 能够实现服务之间的调用和发现

## 一、选择题

### 1. 将服务注册到Eureka Server需要添加哪个依赖？
A) spring-cloud-starter-eureka
B) spring-cloud-starter-netflix-eureka-server
C) spring-cloud-starter-netflix-eureka-client
D) spring-cloud-starter-discovery

**答案：C**

### 2. 在Spring Boot应用中，如何启用服务注册与发现功能？（多选）
A) @EnableEurekaClient注解
B) @EnableDiscoveryClient注解
C) @EnableEurekaServer注解
D) 无需添加注解，自动启用

**答案：AB**

### 3. 服务实例的默认名称是什么？
A) spring.application.name配置的值
B) 随机生成的UUID
C) 主机名
D) 服务端口

**答案：A**

## 二、填空题

### 1. Eureka Client向Eureka Server注册时，需要指定__________地址。

**答案：Eureka Server**

### 2. 服务实例的__________是唯一标识服务实例的重要属性。

**答案：instance-id**

### 3. Eureka Client默认的心跳间隔是__________秒。

**答案：30**

## 三、简答题

### 1. 请简述服务注册与发现的基本流程。

**答案：**
服务注册与发现的基本流程如下：
1. 服务提供者（Eureka Client）启动后，向Eureka Server注册自己的信息（服务名称、IP地址、端口等）
2. 服务提供者定期向Eureka Server发送心跳，报告健康状态
3. 服务消费者（Eureka Client）从Eureka Server获取可用服务列表
4. 服务消费者根据负载均衡策略选择一个服务实例进行调用
5. 如果服务提供者长时间未发送心跳，Eureka Server会将其从服务列表中移除

### 2. 如何自定义服务实例的instance-id？

**答案：**
在application.yml中，可以通过以下配置自定义服务实例的instance-id：
```yaml
eureka:
  instance:
    instance-id: ${spring.application.name}:${server.port}
```

这样配置后，服务实例的instance-id将由服务名称和端口号组成，更易于识别和管理。

## 四、实践题

### 1. 请编写将服务注册到Eureka Server的完整配置

**答案：**

#### 步骤1：添加依赖
在pom.xml中添加Eureka Client依赖：
```xml
<dependencies>
    <dependency>
        <groupId>org.springframework.cloud</groupId>
        <artifactId>spring-cloud-starter-netflix-eureka-client</artifactId>
    </dependency>
    <dependency>
        <groupId>org.springframework.boot</groupId>
        <artifactId>spring-boot-starter-web</artifactId>
    </dependency>
</dependencies>
```

#### 步骤2：配置Eureka Client
在application.yml中添加配置：
```yaml
spring:
  application:
    name: service-provider

server:
  port: 8080

eureka:
  client:
    register-with-eureka: true
    fetch-registry: true
    service-url:
      defaultZone: http://localhost:8761/eureka/
  instance:
    instance-id: ${spring.application.name}:${server.port}
    prefer-ip-address: true
```

#### 步骤3：启用服务注册与发现
在启动类上添加注解：
```java
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.cloud.client.discovery.EnableDiscoveryClient;

@SpringBootApplication
@EnableDiscoveryClient
public class ServiceProviderApplication {
    public static void main(String[] args) {
        SpringApplication.run(ServiceProviderApplication.class, args);
    }
}
```

#### 步骤4：创建测试接口
```java
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class HelloController {
    
    @GetMapping("/hello")
    public String hello() {
        return "Hello from Service Provider!";
    }
}
```

#### 步骤5：启动应用
启动应用后，可以在Eureka Server控制台看到该服务已经注册成功。

### 2. 请编写服务消费者通过Eureka Server调用服务提供者的代码

**答案：**

#### 步骤1：创建服务消费者项目
添加与服务提供者相同的依赖。

#### 步骤2：配置服务消费者
```yaml
spring:
  application:
    name: service-consumer

server:
  port: 8081

eureka:
  client:
    register-with-eureka: true
    fetch-registry: true
    service-url:
      defaultZone: http://localhost:8761/eureka/
```

#### 步骤3：配置RestTemplate
```java
import org.springframework.cloud.client.loadbalancer.LoadBalanced;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.web.client.RestTemplate;

@Configuration
public class RestTemplateConfig {
    
    @Bean
    @LoadBalanced
    public RestTemplate restTemplate() {
        return new RestTemplate();
    }
}
```

#### 步骤4：创建服务调用控制器
```java
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.client.RestTemplate;

@RestController
public class ConsumerController {
    
    @Autowired
    private RestTemplate restTemplate;
    
    @GetMapping("/consumer/hello")
    public String hello() {
        // 使用服务名称调用服务提供者
        String url = "http://service-provider/hello";
        return restTemplate.getForObject(url, String.class);
    }
}
```

#### 步骤5：启动应用并测试
启动服务消费者应用，访问http://localhost:8081/consumer/hello，应该能够看到服务提供者返回的响应。
