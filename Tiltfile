allow_k8s_contexts(k8s_context())

services = [
    'auth-service',
    'order-service',
    'inventory-service',
    'payment-service',
    'delivery-service',
]

for service in services:
    custom_build(
        'localhost:5000/' + service,
        'docker build -t $EXPECTED_REF -f %s/Dockerfile . && docker push $EXPECTED_REF' % service,
        deps = ['.'],
        ignore = [
            '**/bin',
            '**/tmp',
            '.git',
            'pacts',
            'postman',
            'docker.back',
            'k8s',
            'log',
            '*.log',
        ],
    )

k8s_yaml(kustomize('k8s/overlays/dev'))

k8s_resource('auth-service', port_forwards = ['3002:3002'])
k8s_resource('order-service', port_forwards = ['3003:3003'])
k8s_resource('delivery-service', port_forwards = ['8084:8084'])
k8s_resource('grafana', port_forwards = ['4300:3000'])
k8s_resource('kafka-ui', port_forwards = ['8090:8080'])
