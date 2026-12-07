package factory

import (
	"github.com/DharitriCore/drt-go-chain-communication/websocket/data"
	factoryHost "github.com/DharitriCore/drt-go-chain-communication/websocket/factory"
	"github.com/DharitriCore/drt-go-chain-core/core/pubkeyConverter"
	factoryHasher "github.com/DharitriCore/drt-go-chain-core/hashing/factory"
	"github.com/DharitriCore/drt-go-chain-core/marshal"
	factoryMarshaller "github.com/DharitriCore/drt-go-chain-core/marshal/factory"
	"github.com/DharitriCore/drt-go-chain-es-indexer/config"
	"github.com/DharitriCore/drt-go-chain-es-indexer/core"
	"github.com/DharitriCore/drt-go-chain-es-indexer/process/factory"
	"github.com/DharitriCore/drt-go-chain-es-indexer/process/wsindexer"
	logger "github.com/DharitriCore/drt-go-chain-logger"
)

var log = logger.GetOrCreate("elasticindexer")

// CreateWsIndexer will create a new instance of wsindexer.WSClient
func CreateWsIndexer(
	cfg config.Config,
	clusterCfg config.ClusterConfig,
	epochsCfg config.EnableEpochsConfig,
	statusMetrics core.StatusMetricsHandler,
	version string,
	configPathStr string,
) (wsindexer.WSClient, error) {
	wsMarshaller, err := factoryMarshaller.NewMarshalizer(clusterCfg.Config.WebSocket.DataMarshallerType)
	if err != nil {
		return nil, err
	}

	dataIndexer, err := createDataIndexer(cfg, clusterCfg, epochsCfg, wsMarshaller, statusMetrics, version, configPathStr)
	if err != nil {
		return nil, err
	}

	args := wsindexer.ArgsIndexer{
		Marshaller:    wsMarshaller,
		DataIndexer:   dataIndexer,
		StatusMetrics: statusMetrics,
	}
	indexer, err := wsindexer.NewIndexer(args)
	if err != nil {
		return nil, err
	}

	host, err := createWsHost(clusterCfg, wsMarshaller)
	if err != nil {
		return nil, err
	}

	err = host.SetPayloadHandler(indexer)
	if err != nil {
		return nil, err
	}

	return host, nil
}

func createDataIndexer(
	cfg config.Config,
	clusterCfg config.ClusterConfig,
	enableEpochsCfg config.EnableEpochsConfig,
	wsMarshaller marshal.Marshalizer,
	statusMetrics core.StatusMetricsHandler,
	version string,
	configPathStr string,
) (wsindexer.DataIndexer, error) {
	marshaller, err := factoryMarshaller.NewMarshalizer(cfg.Config.Marshaller.Type)
	if err != nil {
		return nil, err
	}
	hasher, err := factoryHasher.NewHasher(cfg.Config.Hasher.Type)
	if err != nil {
		return nil, err
	}
	addressPubkeyConverter, err := pubkeyConverter.NewBech32PubkeyConverter(cfg.Config.AddressConverter.Length, cfg.Config.AddressConverter.Prefix)
	if err != nil {
		return nil, err
	}
	validatorPubkeyConverter, err := pubkeyConverter.NewHexPubkeyConverter(cfg.Config.ValidatorKeysConverter.Length)
	if err != nil {
		return nil, err
	}

	indicesWithPolicies := make([]string, 0)
	if cfg.Config.Policies.Enabled {
		indicesWithPolicies = prepareIndices(cfg.Config.Policies.IndicesWithPolicy, clusterCfg.Config.DisabledIndices)
	}

	return factory.NewIndexer(factory.ArgsIndexerFactory{
		Denomination:             cfg.Config.Economics.Denomination,
		BulkRequestMaxSize:       clusterCfg.Config.ElasticCluster.BulkRequestMaxSizeInBytes,
		Url:                      clusterCfg.Config.ElasticCluster.URL,
		UserName:                 clusterCfg.Config.ElasticCluster.UserName,
		Password:                 clusterCfg.Config.ElasticCluster.Password,
		EnabledIndexes:           prepareIndices(cfg.Config.AvailableIndices, clusterCfg.Config.DisabledIndices),
		IndicesWithPolicy:        indicesWithPolicies,
		Marshalizer:              marshaller,
		Hasher:                   hasher,
		AddressPubkeyConverter:   addressPubkeyConverter,
		ValidatorPubkeyConverter: validatorPubkeyConverter,
		HeaderMarshaller:         wsMarshaller,
		StatusMetrics:            statusMetrics,
		Version:                  version,
		EnableEpochsConfig:       enableEpochsCfg,
		NumWritesInParallel:      clusterCfg.Config.ElasticCluster.NumWritesInParallel,
		UseTemplatesFromFiles:    cfg.Config.UseTemplatesFromFiles,
		ConfigPath:               configPathStr,
	})
}

func prepareIndices(availableIndices, disabledIndices []string) []string {
	indices := make([]string, 0)

	mapDisabledIndices := make(map[string]struct{})
	for _, index := range disabledIndices {
		mapDisabledIndices[index] = struct{}{}
	}

	for _, availableIndex := range availableIndices {
		_, shouldSkip := mapDisabledIndices[availableIndex]
		if shouldSkip {
			continue
		}
		indices = append(indices, availableIndex)
	}

	return indices
}

func createWsHost(clusterCfg config.ClusterConfig, wsMarshaller marshal.Marshalizer) (factoryHost.FullDuplexHost, error) {
	return factoryHost.CreateWebSocketHost(factoryHost.ArgsWebSocketHost{
		WebSocketConfig: data.WebSocketConfig{
			URL:                     clusterCfg.Config.WebSocket.URL,
			WithAcknowledge:         clusterCfg.Config.WebSocket.WithAcknowledge,
			Mode:                    clusterCfg.Config.WebSocket.Mode,
			RetryDurationInSec:      int(clusterCfg.Config.WebSocket.RetryDurationInSec),
			AcknowledgeTimeoutInSec: int(clusterCfg.Config.WebSocket.AckTimeoutInSec),
			BlockingAckOnError:      clusterCfg.Config.WebSocket.BlockingAckOnError,
		},
		Marshaller: wsMarshaller,
		Log:        log,
	})
}
