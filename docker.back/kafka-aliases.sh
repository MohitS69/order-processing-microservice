#!/bin/bash
# Kafka CLI Aliases
# This file will be sourced in your bash session inside the Kafka container

export PATH="/opt/kafka/bin:$PATH"

# Topic management
alias ktop="kafka-topics.sh --bootstrap-server localhost:9092"
alias klist="kafka-topics.sh --bootstrap-server localhost:9092 --list"
alias kdescribe="kafka-topics.sh --bootstrap-server localhost:9092 --describe"
alias kdelete="kafka-topics.sh --bootstrap-server localhost:9092 --delete"

# Producer and Consumer
alias kproduce="kafka-console-producer.sh --bootstrap-server localhost:9092"
alias kconsume="kafka-console-consumer.sh --bootstrap-server localhost:9092"

# Consumer Groups
alias kgroups="kafka-consumer-groups.sh --bootstrap-server localhost:9092"
alias kgroup-list="kafka-consumer-groups.sh --bootstrap-server localhost:9092 --list"
alias kgroup-describe="kafka-consumer-groups.sh --bootstrap-server localhost:9092 --describe"

# Broker info
alias kbrokers="kafka-broker-api-versions.sh --bootstrap-server localhost:9092"

# ACLs (if using authentication)
alias kacls="kafka-acls.sh --bootstrap-server localhost:9092"

# Configs
alias kconfigs="kafka-configs.sh --bootstrap-server localhost:9092"

echo "Kafka aliases loaded! Available commands:"
echo "  klist, ktop, kdescribe, kdelete"
echo "  kproduce, kconsume"
echo "  kgroups, kgroup-list, kgroup-describe"
echo "  kbrokers, kacls, kconfigs"
