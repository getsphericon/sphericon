<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * One effective ceiling: the lowest of the set and the reported value, the set one on a tie
*/
class ProviderLimitValue implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ProviderLimitValue and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ProviderLimitValue
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ProviderLimitValue {
        return new ProviderLimitValue();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'limit' => fn(ParseNode $n) => $o->setLimit($n->getObjectValue([ProviderLimitValue_limit::class, 'createFromDiscriminatorValue'])),
            'source' => fn(ParseNode $n) => $o->setSource($n->getEnumValue(ProviderLimitSource::class)),
        ];
    }

    /**
     * Gets the limit property value. The ceiling in messages; null means this window is not limited
     * @return ProviderLimitValue_limit|null
    */
    public function getLimit(): ?ProviderLimitValue_limit {
        $val = $this->getBackingStore()->get('limit');
        if (is_null($val) || $val instanceof ProviderLimitValue_limit) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'limit'");
    }

    /**
     * Gets the source property value. Where the ceiling comes from; null when there is none
     * @return ProviderLimitSource|null
    */
    public function getSource(): ?ProviderLimitSource {
        $val = $this->getBackingStore()->get('source');
        if (is_null($val) || $val instanceof ProviderLimitSource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'source'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('limit', $this->getLimit());
        $writer->writeEnumValue('source', $this->getSource());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the limit property value. The ceiling in messages; null means this window is not limited
     * @param ProviderLimitValue_limit|null $value Value to set for the limit property.
    */
    public function setLimit(?ProviderLimitValue_limit $value): void {
        $this->getBackingStore()->set('limit', $value);
    }

    /**
     * Sets the source property value. Where the ceiling comes from; null when there is none
     * @param ProviderLimitSource|null $value Value to set for the source property.
    */
    public function setSource(?ProviderLimitSource $value): void {
        $this->getBackingStore()->set('source', $value);
    }

}
