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
 * One of the Workspace's Frequency caps (ADR 0137): at most `maxMessages` marketing messages to oneDestination on the Channel per rolling `periodMinutes`. A cap with a country is for the numbers ofthat country and outranks the Channel's own; one with no maximum removes the cap there. EveryBroadcast and Automation message counts; Transactional messages and Test sends do not.
*/
class FrequencyCap implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new FrequencyCap and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return FrequencyCap
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): FrequencyCap {
        return new FrequencyCap();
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
     * Gets the channel property value. The Channel it counts on
     * @return FrequencyCapChannel|null
    */
    public function getChannel(): ?FrequencyCapChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof FrequencyCapChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the country property value. The country of the numbers it is for, on a phone Channel only; null for every Destination onthe Channel
     * @return CountryCode|null
    */
    public function getCountry(): ?CountryCode {
        $val = $this->getBackingStore()->get('country');
        if (is_null($val) || $val instanceof CountryCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'country'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(FrequencyCapChannel::class)),
            'country' => fn(ParseNode $n) => $o->setCountry($n->getObjectValue([CountryCode::class, 'createFromDiscriminatorValue'])),
            'maxMessages' => fn(ParseNode $n) => $o->setMaxMessages($n->getObjectValue([FrequencyCapMaxMessages::class, 'createFromDiscriminatorValue'])),
            'periodMinutes' => fn(ParseNode $n) => $o->setPeriodMinutes($n->getObjectValue([FrequencyCapPeriodMinutes::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the maxMessages property value. The most marketing messages one Destination receives in the period; null removes the cap
     * @return FrequencyCapMaxMessages|null
    */
    public function getMaxMessages(): ?FrequencyCapMaxMessages {
        $val = $this->getBackingStore()->get('maxMessages');
        if (is_null($val) || $val instanceof FrequencyCapMaxMessages) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'maxMessages'");
    }

    /**
     * Gets the periodMinutes property value. The rolling period in minutes; null exactly when the maximum is
     * @return FrequencyCapPeriodMinutes|null
    */
    public function getPeriodMinutes(): ?FrequencyCapPeriodMinutes {
        $val = $this->getBackingStore()->get('periodMinutes');
        if (is_null($val) || $val instanceof FrequencyCapPeriodMinutes) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'periodMinutes'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeObjectValue('country', $this->getCountry());
        $writer->writeObjectValue('maxMessages', $this->getMaxMessages());
        $writer->writeObjectValue('periodMinutes', $this->getPeriodMinutes());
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
     * Sets the channel property value. The Channel it counts on
     * @param FrequencyCapChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?FrequencyCapChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the country property value. The country of the numbers it is for, on a phone Channel only; null for every Destination onthe Channel
     * @param CountryCode|null $value Value to set for the country property.
    */
    public function setCountry(?CountryCode $value): void {
        $this->getBackingStore()->set('country', $value);
    }

    /**
     * Sets the maxMessages property value. The most marketing messages one Destination receives in the period; null removes the cap
     * @param FrequencyCapMaxMessages|null $value Value to set for the maxMessages property.
    */
    public function setMaxMessages(?FrequencyCapMaxMessages $value): void {
        $this->getBackingStore()->set('maxMessages', $value);
    }

    /**
     * Sets the periodMinutes property value. The rolling period in minutes; null exactly when the maximum is
     * @param FrequencyCapPeriodMinutes|null $value Value to set for the periodMinutes property.
    */
    public function setPeriodMinutes(?FrequencyCapPeriodMinutes $value): void {
        $this->getBackingStore()->set('periodMinutes', $value);
    }

}
