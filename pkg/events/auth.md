# Auth Events Package Documentation

Package untuk menghandle event dari auth service menggunakan RabbitMQ dengan retry mechanism dan dead letter queue.

## Table of Contents

- [Overview](#overview)
- [Setup](#setup)
- [Usage](#usage)
- [Event Handlers](#event-handlers)
- [Troubleshooting](#troubleshooting)

## Overview

Package `auth_event` menyediakan:
- Consumer untuk menerima auth events dari RabbitMQ AuthService
- Retry mechanism menggunakan delayed exchange
- Dead letter queue untuk failed messages
- Event listener interface untuk custom handlers

### Supported Events

| Event Type     | Description       | Payload                                    |
| -------------- | ----------------- | ------------------------------------------ |
| `user.updated` | User data updated | `AuthEventPayload` dengan `updated_fields` |


## Setup

### 1. Environment Variables

```env
# RabbitMQ Configuration
RABBIT_CONNECTION=amqp://user:password@localhost:5672/

# App Configuration
APP_SERVICE_NAME=your-service-name

### 2. Dependencies

Ensure you have these dependencies in your `go.mod`:

```go
require (
    github.com/rabbitmq/amqp091-go v1.9.0
    github.com/spf13/viper v1.17.0
)
```

### 3. Infrastructure Setup

```go
// In your main.go - Infrastructure initialization
package main

import (
    "context"
    "log/slog"
    "os"

    auth_event "github.com/your-project/internal/pkg/events/auth"
    "github.com/your-project/internal/infrastructure"
    "github.com/spf13/viper"
)

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Initialize Viper for configuration
    infrastructure.NewViper()

    // Initialize RabbitMQ connection
    rabbit := infrastructure.NewRabbit(infrastructure.RabbitConfig{
        RabbitConnection: viper.GetString("RABBIT_CONNECTION"),
    })
    defer rabbit.Close()

    // ... rest of your setup
}
```

### 4. Auth Event Consumer Setup

```go
// In your main.go - Auth Event Consumer setup
func main() {
    // ... infrastructure setup ...

    // Configure Auth Event Consumer
    authEventConfig := auth_event.AuthEventConfig{
        ConsumerName:  viper.GetString("APP_SERVICE_NAME") + "@" + viper.GetString("APP_VERSION"),
        QueueName:     "your-service.auth_events.queue", // Use your service name
        ExchangeDLX:   "your-service.auth_events.dlx",
        RetryDelay:    viper.GetInt("AUTH_EVENT_RETRY_DELAY"),    // Default: 5000ms
        MaxRetryCount: viper.GetInt("AUTH_EVENT_MAX_RETRY"),      // Default: 3
    }

    // Declare RabbitMQ exchanges and queues
    authEventConsumerMq, err := auth_event.
        NewAuthEventConsumer(rabbit, &authEventConfig).
        Declare(ctx)
    if err != nil {
        slog.Error("failed RabbitMq.AuthEventConsumer: declare exchange and queue", slog.Any("error", err))
        os.Exit(1)
    }

    // Create consumer service
    authEventConsumerService := auth_event.NewAuthEventConsumerService(
        authEventConsumerMq,
        &authEventConfig,
    )

    // Add your event handlers (see next section)
    authEventConsumerService.AddHandler(yourEventHandler)

    // Start the consumer
    if err = authEventConsumerService.Start(ctx); err != nil {
        slog.Error("failed to start auth event consumer", slog.Any("error", err))
        os.Exit(1)
    }

    // ... rest of your main function ...
}
```

## Usage

### Creating Event Handlers

#### 1. Implement AuthEventHandler Interface

```go
// internal/core/events/user_event_handler.go
package events

import (
    "context"
    "log/slog"

    auth_event "github.com/your-project/internal/pkg/events/auth"
)

type UserEventHandler struct {
    userRepo UserRepository
    // Add your dependencies here
}

// OnAuthEvent implements auth_event.AuthEventHandler
func (h *UserEventHandler) OnAuthEvent(ctx context.Context, event auth_event.AuthEventPayload) error {
    switch event.GetEventType() {
    case auth_event.UserUpdated:
        return h.processUserUpdate(ctx, event)
    default:
        slog.Warn("Unknown auth event type, ignoring",
            "event", event.Event,
            "user_id", event.Data.ID)
        return nil
    }
}

func (h *UserEventHandler) processUserUpdate(ctx context.Context, event auth_event.AuthEventPayload) error {
    // Check if there are any updated fields
    if len(event.UpdatedFields) == 0 {
        slog.Info("No updated fields in user update event",
            "user_id", event.Data.ID)
        return nil
    }

    // Handle specific field updates
    switch {
    case event.ContainsField("fullname"):
        return h.handleFullnameUpdate(ctx, event)
    case event.ContainsField("email"):
        return h.handleEmailUpdate(ctx, event)
    case event.ContainsField("status"):
        return h.handleStatusUpdate(ctx, event)
    default:
        slog.Info("No relevant fields updated",
            "user_id", event.Data.ID,
            "updated_fields", event.UpdatedFields)
        return nil
    }
}

func (h *UserEventHandler) handleFullnameUpdate(ctx context.Context, event auth_event.AuthEventPayload) error {
    slog.Info("Processing fullname update",
        "user_id", event.Data.ID,
        "old_fullname", "unknown", // You can track this if needed
        "new_fullname", event.Data.Fullname)

    // Update user fullname in your database
    err := h.userRepo.UpdateUserFullname(ctx, event.Data.ID, event.Data.Fullname)
    if err != nil {
        slog.Error("Failed to update user fullname",
            "user_id", event.Data.ID,
            "error", err)
        return err
    }

    slog.Info("Successfully updated user fullname",
        "user_id", event.Data.ID,
        "new_fullname", event.Data.Fullname)

    return nil
}

func (h *UserEventHandler) handleEmailUpdate(ctx context.Context, event auth_event.AuthEventPayload) error {
    // Implement email update logic
    return h.userRepo.UpdateUserEmail(ctx, event.Data.ID, event.Data.Email)
}

func (h *UserEventHandler) handleStatusUpdate(ctx context.Context, event auth_event.AuthEventPayload) error {
    // Implement status update logic
    return h.userRepo.UpdateUserStatus(ctx, event.Data.ID, event.Data.Status)
}
```

#### 2. Repository Example

```go
// internal/framework/secondary/repository/user_repository.go
package repository

import (
    "context"

    "gorm.io/gorm"
)

type UserRepository interface {
    UpdateUserFullname(ctx context.Context, userID uint, fullname string) error
    UpdateUserEmail(ctx context.Context, userID uint, email string) error
    UpdateUserStatus(ctx context.Context, userID uint, status string) error
}

type userRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) UpdateUserFullname(ctx context.Context, userID uint, fullname string) error {
    // Example: Update user records that reference this user
    result := r.db.WithContext(ctx).
        Model(&YourEntity{}).
        Where("user_id = ?", userID).
        Update("user_fullname", fullname)

    if result.Error != nil {
        return result.Error
    }

    slog.Info("Updated user fullname in database",
        "user_id", userID,
        "affected_rows", result.RowsAffected,
        "new_fullname", fullname)

    return nil
}

// Implement other methods...
```

#### 3. Integration in Main

```go
// In your main.go - Add the handler
func main() {
    // ... previous setup ...

    // Initialize your repository
    userRepo := repository.NewUserRepository(db.GetClientGorm())

    // Create your event handler
    userEventHandler := &events.UserEventHandler{
        userRepo: userRepo,
    }

    // Add handler to auth event consumer
    authEventConsumerService.AddHandler(userEventHandler)

    // ... rest of setup ...
}
```

## Event Handlers

### Multiple Handlers Example

```go
// You can register multiple handlers for different purposes

// Handler 1: Update user data in local database
userSyncHandler := &events.UserSyncHandler{
    userRepo: userRepo,
}

// Handler 2: Update cached user data
userCacheHandler := &events.UserCacheHandler{
    cacheService: cacheService,
}

// Handler 3: Send notifications about user changes
userNotificationHandler := &events.UserNotificationHandler{
    notificationService: notificationService,
}

// Register all handlers
authEventConsumerService.AddHandler(userSyncHandler)
authEventConsumerService.AddHandler(userCacheHandler)
authEventConsumerService.AddHandler(userNotificationHandler)
```

### Error Handling in Handlers

```go
func (h *UserEventHandler) OnAuthEvent(ctx context.Context, event auth_event.AuthEventPayload) error {
    // Always add proper error handling
    defer func() {
        if r := recover(); r != nil {
            slog.Error("Panic in auth event handler",
                "panic", r,
                "event", event.Event,
                "user_id", event.Data.ID)
        }
    }()

    switch event.GetEventType() {
    case auth_event.UserUpdated:
        if err := h.processUserUpdate(ctx, event); err != nil {
            // Log the error with context
            slog.Error("Failed to process user update event",
                "error", err,
                "user_id", event.Data.ID,
                "event", event.Event,q
                "updated_fields", event.UpdatedFields)
            return err // This will trigger retry mechanism
        }
        return nil
    default:
        slog.Warn("Unknown auth event type, ignoring",
            "event", event.Event,
            "user_id", event.Data.ID)
        return nil // Don't return error for unknown events
    }
}
```

## Troubleshooting

### Masalah Umum

#### 1. Consumer Tidak Jalan

Solusi:
- Periksa connection string RabbitMQ
- Pastikan RabbitMQ aktif
- Cek apakah plugin delayed exchange sudah di-enable:
  ```
  rabbitmq-plugins enable rabbitmq_delayed_message_exchange
  ```

#### 2. Pesan Langsung Masuk DLX

Solusi:
- Periksa konfigurasi `MaxRetryCount`
- Pastikan handler tidak mengembalikan error permanen
- Review error handling

#### 3. Infinite Retry

Solusi:
- Pastikan logika attempt benar
- Periksa `MaxRetryCount`
- Pastikan panic ditangani

#### 4. Handler Error atau Panic

Solusi:
- Tambahkan recovery
- Gunakan structured logging
- Test handler satu per satu

## Best Practices

1. **Error Handling** harus benar agar retry berjalan semestinya
2. **Idempotency**, handler harus aman dipanggil berkali-kali
3. **Logging** dengan konteks lengkap
4. **Testing** baik success maupun failure
5. **Monitoring** queue depth & processing time
6. **Graceful Shutdown**

## Referensi Konfigurasi

| Config Key          | Default | Deskripsi                             |
| ------------------- | ------- | ------------------------------------- |
| `RABBIT_CONNECTION` | -       | RabbitMQ connection string            |
| `APP_SERVICE_NAME`  | -       | Nama service untuk identitas consumer |

---

Untuk contoh penggunaan lengkap, lihat implementasi di claim service:
`/internal/core/events/ba_kesepakatan_claim_auth_event.go`
