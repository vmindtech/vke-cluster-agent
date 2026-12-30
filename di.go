package di

import (
	"github.com/vmindtech/vke-cluster-agent/config"
	"github.com/vmindtech/vke-cluster-agent/internal/service"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func InitAppService(k8sClient *kubernetes.Clientset, k8sConfig *rest.Config) (service.IAppService, error) {
	tlsConfig, err := service.NewTLSConfig(config.GlobalConfig.GetVKEConfig().CACert)
	if err != nil {
		return nil, err
	}

	openstackService := service.NewOpenstackService(tlsConfig)
	vkeService := service.NewVKEService(tlsConfig)
	return service.NewAppService(openstackService, vkeService, k8sClient, k8sConfig), nil
}
