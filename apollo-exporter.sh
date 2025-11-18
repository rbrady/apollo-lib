#!/bin/bash
# apollo-exporter.sh
# Generates Prometheus metrics from Apollo CLI data

set -euo pipefail

# Configuration
ENVIRONMENT="${APOLLO_ENVIRONMENT:-fedstart-staging-48f4}"
OUTPUT_FILE="${METRICS_FILE:-/tmp/apollo_metrics.prom}"

# Temporary files for processing
ENTITIES_FILE=$(mktemp)
RECALLS_CACHE=$(mktemp)

# Cleanup on exit
trap "rm -f $ENTITIES_FILE $RECALLS_CACHE" EXIT

# Function to get all entities in the environment
get_entities() {
    apollo-cli entity list -e "$ENVIRONMENT" -o json > "$ENTITIES_FILE"
}

# Function to check if a specific version is recalled
# Returns "1" if recalled, "0" if not recalled
check_version_recalled() {
    local product_id="$1"
    local version="$2"

    # Check cache first
    local cache_key="${product_id}:${version}"
    if grep -q "^${cache_key}=" "$RECALLS_CACHE" 2>/dev/null; then
        grep "^${cache_key}=" "$RECALLS_CACHE" | cut -d'=' -f2
        return
    fi

    # Query Apollo for product release list
    local is_recalled=$(apollo-cli product-release list -p "$product_id" -o json 2>/dev/null | \
        jq -r --arg ver "$version" \
        '.[] | select(.mavenCoordinate | endswith(":\($ver)")) | .isRecalled // false')

    # Convert to 1 or 0
    if [ "$is_recalled" = "true" ]; then
        echo "${cache_key}=1" >> "$RECALLS_CACHE"
        echo "1"
    else
        echo "${cache_key}=0" >> "$RECALLS_CACHE"
        echo "0"
    fi
}

# Function to generate apollo_entity_info metrics
generate_entity_info_metrics() {
    echo "# HELP apollo_entity_info Apollo entity deployment info"
    echo "# TYPE apollo_entity_info gauge"

    export ENVIRONMENT
    jq -r '.[] |
        .versions[] as $version |
        "apollo_entity_info{" +
        "entity_id=\"" + .["apollo-entity-id"] + "\"," +
        "product_id=\"" + .["product-id"] + "\"," +
        "release_channel=\"" + .["release-channel"] + "\"," +
        "version=\"" + $version + "\"," +
        "environment=\"" + env.ENVIRONMENT + "\"" +
        "} 1"' "$ENTITIES_FILE"
}

# Function to generate apollo_entity_recalled metrics
generate_entity_recalled_metrics() {
    echo "# HELP apollo_entity_recalled Count of Apollo entities in recall status"
    echo "# TYPE apollo_entity_recalled gauge"

    # Process each entity
    jq -c '.[]' "$ENTITIES_FILE" | while read -r entity; do
        local entity_id=$(echo "$entity" | jq -r '.["apollo-entity-id"]')
        local product_id=$(echo "$entity" | jq -r '.["product-id"]')
        local release_channel=$(echo "$entity" | jq -r '.["release-channel"]')

        # Process each version (though typically there's only one)
        echo "$entity" | jq -r '.versions[]' | while read -r version; do
            # Check if this version is recalled
            local is_recalled=$(check_version_recalled "$product_id" "$version")

            echo "apollo_entity_recalled{entity_id=\"${entity_id}\",product_id=\"${product_id}\",release_channel=\"${release_channel}\",version=\"${version}\",environment=\"${ENVIRONMENT}\"} ${is_recalled}"
        done
    done
}

# Main execution
main() {
    echo "Fetching entities from Apollo environment: $ENVIRONMENT" >&2
    get_entities

    echo "Generating metrics..." >&2
    {
        generate_entity_info_metrics
        echo ""
        generate_entity_recalled_metrics
    } > "$OUTPUT_FILE"

    echo "Metrics written to: $OUTPUT_FILE" >&2

    # Also output to stdout if requested
    if [ "${PRINT_METRICS:-false}" = "true" ]; then
        cat "$OUTPUT_FILE"
    fi
}

# Run main function
main "$@"
