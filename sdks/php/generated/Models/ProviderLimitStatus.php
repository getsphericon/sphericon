<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The Provider limit as enforced
*/
class ProviderLimitStatus implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ProviderLimitStatus and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ProviderLimitStatus
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ProviderLimitStatus {
        return new ProviderLimitStatus();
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
            'perDay' => fn(ParseNode $n) => $o->setPerDay($n->getObjectValue([ProviderLimitValue::class, 'createFromDiscriminatorValue'])),
            'perSecond' => fn(ParseNode $n) => $o->setPerSecond($n->getObjectValue([ProviderLimitValue::class, 'createFromDiscriminatorValue'])),
            'sentLast24h' => fn(ParseNode $n) => $o->setSentLast24h($n->getIntegerValue()),
            'warnings' => fn(ParseNode $n) => $o->setWarnings($n->getCollectionOfEnumValues(ProviderLimitWarning::class)),
        ];
    }

    /**
     * Gets the perDay property value. Most messages per rolling 24 hours
     * @return ProviderLimitValue|null
    */
    public function getPerDay(): ?ProviderLimitValue {
        $val = $this->getBackingStore()->get('perDay');
        if (is_null($val) || $val instanceof ProviderLimitValue) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'perDay'");
    }

    /**
     * Gets the perSecond property value. Most messages per second
     * @return ProviderLimitValue|null
    */
    public function getPerSecond(): ?ProviderLimitValue {
        $val = $this->getBackingStore()->get('perSecond');
        if (is_null($val) || $val instanceof ProviderLimitValue) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'perSecond'");
    }

    /**
     * Gets the sentLast24h property value. Messages sent through the Connection over the last 24 hours, by every Integration through it: what the provider's own quota counts
     * @return int|null
    */
    public function getSentLast24h(): ?int {
        $val = $this->getBackingStore()->get('sentLast24h');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sentLast24h'");
    }

    /**
     * Gets the warnings property value. Reasons to review the limit; empty when there is nothing to flag
     * @return array<ProviderLimitWarning>|null
    */
    public function getWarnings(): ?array {
        $val = $this->getBackingStore()->get('warnings');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ProviderLimitWarning::class);
            /** @var array<ProviderLimitWarning>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'warnings'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('perDay', $this->getPerDay());
        $writer->writeObjectValue('perSecond', $this->getPerSecond());
        $writer->writeIntegerValue('sentLast24h', $this->getSentLast24h());
        $writer->writeCollectionOfEnumValues('warnings', $this->getWarnings());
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
     * Sets the perDay property value. Most messages per rolling 24 hours
     * @param ProviderLimitValue|null $value Value to set for the perDay property.
    */
    public function setPerDay(?ProviderLimitValue $value): void {
        $this->getBackingStore()->set('perDay', $value);
    }

    /**
     * Sets the perSecond property value. Most messages per second
     * @param ProviderLimitValue|null $value Value to set for the perSecond property.
    */
    public function setPerSecond(?ProviderLimitValue $value): void {
        $this->getBackingStore()->set('perSecond', $value);
    }

    /**
     * Sets the sentLast24h property value. Messages sent through the Connection over the last 24 hours, by every Integration through it: what the provider's own quota counts
     * @param int|null $value Value to set for the sentLast24h property.
    */
    public function setSentLast24h(?int $value): void {
        $this->getBackingStore()->set('sentLast24h', $value);
    }

    /**
     * Sets the warnings property value. Reasons to review the limit; empty when there is nothing to flag
     * @param array<ProviderLimitWarning>|null $value Value to set for the warnings property.
    */
    public function setWarnings(?array $value): void {
        $this->getBackingStore()->set('warnings', $value);
    }

}
