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
 * The messages a rate is counted over: the Broadcast and Automation messages with Engagement tracking
*/
class AnalyticsClickCohort implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AnalyticsClickCohort and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AnalyticsClickCohort
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AnalyticsClickCohort {
        return new AnalyticsClickCohort();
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
     * Gets the clicked property value. Tracked messages a person clicked, each once
     * @return int|null
    */
    public function getClicked(): ?int {
        $val = $this->getBackingStore()->get('clicked');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clicked'");
    }

    /**
     * Gets the clickRate property value. Clicked ÷ tracked (0–1)
     * @return float|null
    */
    public function getClickRate(): ?float {
        $val = $this->getBackingStore()->get('clickRate');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clickRate'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'clicked' => fn(ParseNode $n) => $o->setClicked($n->getIntegerValue()),
            'clickRate' => fn(ParseNode $n) => $o->setClickRate($n->getFloatValue()),
            'tracked' => fn(ParseNode $n) => $o->setTracked($n->getIntegerValue()),
            'untracked' => fn(ParseNode $n) => $o->setUntracked($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the tracked property value. Tracked messages: the denominator of the click rate and, on email, of the open rate
     * @return int|null
    */
    public function getTracked(): ?int {
        $val = $this->getBackingStore()->get('tracked');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tracked'");
    }

    /**
     * Gets the untracked property value. Broadcast and Automation messages with no tracking, in no rate
     * @return int|null
    */
    public function getUntracked(): ?int {
        $val = $this->getBackingStore()->get('untracked');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'untracked'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('clicked', $this->getClicked());
        $writer->writeFloatValue('clickRate', $this->getClickRate());
        $writer->writeIntegerValue('tracked', $this->getTracked());
        $writer->writeIntegerValue('untracked', $this->getUntracked());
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
     * Sets the clicked property value. Tracked messages a person clicked, each once
     * @param int|null $value Value to set for the clicked property.
    */
    public function setClicked(?int $value): void {
        $this->getBackingStore()->set('clicked', $value);
    }

    /**
     * Sets the clickRate property value. Clicked ÷ tracked (0–1)
     * @param float|null $value Value to set for the clickRate property.
    */
    public function setClickRate(?float $value): void {
        $this->getBackingStore()->set('clickRate', $value);
    }

    /**
     * Sets the tracked property value. Tracked messages: the denominator of the click rate and, on email, of the open rate
     * @param int|null $value Value to set for the tracked property.
    */
    public function setTracked(?int $value): void {
        $this->getBackingStore()->set('tracked', $value);
    }

    /**
     * Sets the untracked property value. Broadcast and Automation messages with no tracking, in no rate
     * @param int|null $value Value to set for the untracked property.
    */
    public function setUntracked(?int $value): void {
        $this->getBackingStore()->set('untracked', $value);
    }

}
