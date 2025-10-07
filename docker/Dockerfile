FROM rabbitmq:3-management-alpine

# Установка curl, если его нет
RUN apk add --no-cache curl

# Загрузка плагина с помощью curl и включение плагина
RUN curl -L -o /opt/rabbitmq/plugins/rabbitmq_delayed_message_exchange-3.13.0.ez \
    https://github.com/rabbitmq/rabbitmq-delayed-message-exchange/releases/download/v3.13.0/rabbitmq_delayed_message_exchange-3.13.0.ez && \
    rabbitmq-plugins enable rabbitmq_delayed_message_exchange