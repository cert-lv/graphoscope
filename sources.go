package main

import (
	"fmt"
	"os"
	"plugin"
	"reflect"
	"time"

	yaml "gopkg.in/yaml.v3"

	"github.com/cert-lv/graphoscope/pdk"
)

var (
	// Loaded plugins
	plugins map[string]any

	// Collectors for the preconfigured data sources.
	// Is a map of data source's name -> related plugin
	collectors map[string]pdk.SourcePlugin

	// Processors of the data received by the collectors,
	// runs in a background for each entry
	processors = []pdk.ProcessorPlugin{}

	// In a Web GUI do not display some elements
	// when there are no non-global data sources
	nonGlobalExist = false

	// A list of all known data sources fields
	// for the Web GUI autocomplete
	fields map[string][]string
)

/*
 * Load plugins from a configured directory
 */
func loadPlugins() error {
	plugins = make(map[string]any)

	// Load several types of plugins
	for _, group := range []string{"sources", "processors", "outputs"} {

		files, err := os.ReadDir(config.Plugins + "/" + group)
		if err != nil {
			return fmt.Errorf("Can't read from '%s' directory: %s", config.Plugins+"/"+group, err.Error())
		}

		for _, f := range files {
			// Skip non-plugin files
			name := f.Name()
			if name[len(name)-3:] != ".so" {
				continue
			}

			// Open a .so file to load the symbols
			plug, err := plugin.Open(config.Plugins + "/" + group + "/" + name)
			if err != nil {
				return fmt.Errorf("Can't open '%s': %s", name, err.Error())
			}

			// Look up the main plugin's symbol
			symPlugin, err := plug.Lookup("Plugin")
			if err != nil {
				return fmt.Errorf("Can't lookup symbol 'Plugin' in '%s': %s", name, err.Error())
			}

			// Get plugin name
			symName, err := plug.Lookup("Name")
			if err != nil {
				return fmt.Errorf("Can't lookup symbol 'Name' in '%s': %s", name, err.Error())
			}
			pName, ok := symName.(*string)
			if !ok {
				return fmt.Errorf("Unexpected plugin name type in '%s': %T, '*string' expected", name, pName)
			}

			// Get plugin version
			symVersion, err := plug.Lookup("Version")
			if err != nil {
				return fmt.Errorf("Can't lookup symbol 'Version' in '%s': %s", name, err.Error())
			}
			pVersion, ok := symVersion.(*string)
			if !ok {
				return fmt.Errorf("Unexpected plugin version type in '%s': %T, '*string' expected", name, pVersion)
			}

			plugins[*pName] = symPlugin

			log.Info().
				Str("plugin", *pName).
				Msg("Plugin loaded, version " + *pVersion)
		}
	}

	return nil
}

/*
 * Setup collectors for the predefined data sources
 */
func setupCollectors() error {
	// Clear old content
	collectors = make(map[string]pdk.SourcePlugin)

	definitions, err := db.getDefinitions()
	if err != nil {
		return fmt.Errorf("Can't get definitions: %s", err.Error())
	}

	// A map of data sources fields,
	// source name -> list
	fields = make(map[string][]string)

	// Reset flag in case collectors are reloaded without service restart
	nonGlobalExist = false

	for _, label := range definitions["sources"] {
		def, err := db.getDefinition(label)
		if err != nil {
			log.Error().Msgf("Can't load definition '%s': %s", label, err.Error())
			continue
		}

		// Skip disabled collectors
		if !def.Enable {
			log.Info().Msgf("Skip definition: %s", label)
			continue
		}

		source := &pdk.Source{}
		err = yaml.Unmarshal([]byte(def.Content), &source)
		if err != nil {
			log.Error().Msgf("Can't unmarshall definition '%s': %s", label, err.Error())
			continue
		}

		// Set default values if not specified
		if source.Timeout == 0*time.Second {
			source.Timeout = 60 * time.Second
		}

		source.Label = label

		// Use needed plugin
		raw, exists := plugins[source.Plugin]
		if !exists || raw == nil {
			log.Error().
				Str("source", source.Name).
				Str("plugin", source.Plugin).
				Msg("No such plugin required by a collector")
			continue
		}

		plugin, ok := raw.(pdk.SourcePlugin)
		if !ok {
			var reason any
			func() {
				defer func() { reason = recover() }()
				_ = raw.(pdk.SourcePlugin)
			}()

			log.Error().
				Str("source", source.Name).
				Str("plugin", source.Plugin).
				Msgf("Incomplete plugin: %v", reason)
			continue
		}

		// Clone interface to avoid pointers in "collectors" to the same value
		collectorIntf := reflect.New(reflect.TypeOf(plugin).Elem())
		clone := collectorIntf.Interface().(pdk.SourcePlugin)

		// Close previous connection if exists
		err = clone.Stop()
		if err != nil {
			log.Error().
				Str("source", source.Name).
				Str("plugin", source.Plugin).
				Msg("Can't stop collector: " + err.Error())
			continue
		}

		// Set current unique parameters
		err = clone.Setup(source, config.Limit)
		if err != nil {
			log.Error().
				Str("source", source.Name).
				Str("plugin", source.Plugin).
				Msg("Can't setup: " + err.Error())
			continue
		}

		// Get all the possible field names
		list, err := clone.Fields()
		if err != nil {
			log.Error().
				Str("source", source.Name).
				Str("plugin", source.Plugin).
				Msg("Can't get fields: " + err.Error())
		}

		// Prevent NULL values in resulting JSON
		if len(list) == 0 {
			list = make([]string, 0)
		}

		// Rename common field names
		for renamed, old := range clone.Conf().ReplaceFields {
			for i, field := range list {
				if field == old {
					list[i] = renamed
					break
				}
			}
		}

		// Merge field names with a global list
		fields[source.Name] = list

		if !clone.Conf().InGlobal {
			nonGlobalExist = true
		}

		// Store collectors to be usable by the end-users
		collectors[source.Name] = clone

		log.Info().
			Str("source", source.Name).
			Str("plugin", source.Plugin).
			Msg("Collector initialized")
	}

	return nil
}

/*
 * Setup processors of the data sources received data
 */
func setupProcessors() error {
	// Clear old content
	processors = []pdk.ProcessorPlugin{}

	definitions, err := db.getDefinitions()
	if err != nil {
		return fmt.Errorf("Can't get definitions: %s", err.Error())
	}

	for _, label := range definitions["processors"] {
		def, err := db.getDefinition(label)
		if err != nil {
			log.Error().Msgf("Can't load definition '%s': %s", label, err.Error())
			continue
		}

		// Skip disabled processors
		if !def.Enable {
			log.Info().Msgf("Skip definition: %s", label)
			continue
		}

		processor := &pdk.Processor{}
		err = yaml.Unmarshal([]byte(def.Content), &processor)
		if err != nil {
			log.Error().Msgf("Can't unmarshall definition '%s': %s", label, err.Error())
			continue
		}

		// Set default values if not specified
		if processor.Timeout == 0*time.Second {
			processor.Timeout = 60 * time.Second
		}

		// Use needed plugin
		plugin, ok := plugins[processor.Plugin].(pdk.ProcessorPlugin)
		if !ok {
			log.Error().
				Str("process", processor.Name).
				Str("plugin", processor.Plugin).
				Msg("No such plugin required by a processor")
			continue
		}

		// Clone interface to avoid pointers in "processors" to the same value
		processorIntf := reflect.New(reflect.TypeOf(plugin).Elem())
		clone := processorIntf.Interface().(pdk.ProcessorPlugin)

		// Close previous connection if exists
		err = clone.Stop()
		if err != nil {
			log.Error().
				Str("process", processor.Name).
				Str("plugin", processor.Plugin).
				Msg("Can't stop processor: " + err.Error())
			continue
		}

		// Set current unique parameters
		err = clone.Setup(processor)
		if err != nil {
			log.Error().
				Str("process", processor.Name).
				Str("plugin", processor.Plugin).
				Msg("Can't setup: " + err.Error())
			continue
		}

		// Store processors to be usable by the end-users
		processors = append(processors, clone)

		log.Info().
			Str("processor", processor.Name).
			Str("plugin", processor.Plugin).
			Msg("Processor initialized")
	}

	return nil
}
