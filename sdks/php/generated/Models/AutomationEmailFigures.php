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
 * Email delivery and engagement for this Automation.
*/
class AutomationEmailFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationEmailFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationEmailFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationEmailFigures {
        return new AutomationEmailFigures();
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
     * Gets the bounced property value. Outbound messages with a bounce stamp.
     * @return int|null
    */
    public function getBounced(): ?int {
        $val = $this->getBackingStore()->get('bounced');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bounced'");
    }

    /**
     * Gets the captured property value. Outbound messages captured by a Test inbox.
     * @return int|null
    */
    public function getCaptured(): ?int {
        $val = $this->getBackingStore()->get('captured');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'captured'");
    }

    /**
     * Gets the channel property value. The channel property
     * @return AutomationEmailFigures_channel|null
    */
    public function getChannel(): ?AutomationEmailFigures_channel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof AutomationEmailFigures_channel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the clicks property value. Human click Events on this Channel, including repeated clicks.
     * @return int|null
    */
    public function getClicks(): ?int {
        $val = $this->getBackingStore()->get('clicks');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clicks'");
    }

    /**
     * Gets the complained property value. Outbound messages with a complaint stamp.
     * @return int|null
    */
    public function getComplained(): ?int {
        $val = $this->getBackingStore()->get('complained');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complained'");
    }

    /**
     * Gets the delivered property value. Outbound messages with a provider delivery stamp, excluding Test inbox captures.
     * @return int|null
    */
    public function getDelivered(): ?int {
        $val = $this->getBackingStore()->get('delivered');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'delivered'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'bounced' => fn(ParseNode $n) => $o->setBounced($n->getIntegerValue()),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getIntegerValue()),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(AutomationEmailFigures_channel::class)),
            'clicks' => fn(ParseNode $n) => $o->setClicks($n->getIntegerValue()),
            'complained' => fn(ParseNode $n) => $o->setComplained($n->getIntegerValue()),
            'delivered' => fn(ParseNode $n) => $o->setDelivered($n->getIntegerValue()),
            'machineOpens' => fn(ParseNode $n) => $o->setMachineOpens($n->getObjectValue([OpenCount::class, 'createFromDiscriminatorValue'])),
            'opens' => fn(ParseNode $n) => $o->setOpens($n->getObjectValue([OpenCount::class, 'createFromDiscriminatorValue'])),
            'unsubscribed' => fn(ParseNode $n) => $o->setUnsubscribed($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the machineOpens property value. Machine open Events, including repeats.
     * @return OpenCount|null
    */
    public function getMachineOpens(): ?OpenCount {
        $val = $this->getBackingStore()->get('machineOpens');
        if (is_null($val) || $val instanceof OpenCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'machineOpens'");
    }

    /**
     * Gets the opens property value. Human open Events, including repeats.
     * @return OpenCount|null
    */
    public function getOpens(): ?OpenCount {
        $val = $this->getBackingStore()->get('opens');
        if (is_null($val) || $val instanceof OpenCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'opens'");
    }

    /**
     * Gets the unsubscribed property value. Outbound messages answered by an opt-out. The count survives a Contact's Erasure.
     * @return int|null
    */
    public function getUnsubscribed(): ?int {
        $val = $this->getBackingStore()->get('unsubscribed');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsubscribed'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('bounced', $this->getBounced());
        $writer->writeIntegerValue('captured', $this->getCaptured());
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeIntegerValue('clicks', $this->getClicks());
        $writer->writeIntegerValue('complained', $this->getComplained());
        $writer->writeIntegerValue('delivered', $this->getDelivered());
        $writer->writeObjectValue('machineOpens', $this->getMachineOpens());
        $writer->writeObjectValue('opens', $this->getOpens());
        $writer->writeIntegerValue('unsubscribed', $this->getUnsubscribed());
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
     * Sets the bounced property value. Outbound messages with a bounce stamp.
     * @param int|null $value Value to set for the bounced property.
    */
    public function setBounced(?int $value): void {
        $this->getBackingStore()->set('bounced', $value);
    }

    /**
     * Sets the captured property value. Outbound messages captured by a Test inbox.
     * @param int|null $value Value to set for the captured property.
    */
    public function setCaptured(?int $value): void {
        $this->getBackingStore()->set('captured', $value);
    }

    /**
     * Sets the channel property value. The channel property
     * @param AutomationEmailFigures_channel|null $value Value to set for the channel property.
    */
    public function setChannel(?AutomationEmailFigures_channel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the clicks property value. Human click Events on this Channel, including repeated clicks.
     * @param int|null $value Value to set for the clicks property.
    */
    public function setClicks(?int $value): void {
        $this->getBackingStore()->set('clicks', $value);
    }

    /**
     * Sets the complained property value. Outbound messages with a complaint stamp.
     * @param int|null $value Value to set for the complained property.
    */
    public function setComplained(?int $value): void {
        $this->getBackingStore()->set('complained', $value);
    }

    /**
     * Sets the delivered property value. Outbound messages with a provider delivery stamp, excluding Test inbox captures.
     * @param int|null $value Value to set for the delivered property.
    */
    public function setDelivered(?int $value): void {
        $this->getBackingStore()->set('delivered', $value);
    }

    /**
     * Sets the machineOpens property value. Machine open Events, including repeats.
     * @param OpenCount|null $value Value to set for the machineOpens property.
    */
    public function setMachineOpens(?OpenCount $value): void {
        $this->getBackingStore()->set('machineOpens', $value);
    }

    /**
     * Sets the opens property value. Human open Events, including repeats.
     * @param OpenCount|null $value Value to set for the opens property.
    */
    public function setOpens(?OpenCount $value): void {
        $this->getBackingStore()->set('opens', $value);
    }

    /**
     * Sets the unsubscribed property value. Outbound messages answered by an opt-out. The count survives a Contact's Erasure.
     * @param int|null $value Value to set for the unsubscribed property.
    */
    public function setUnsubscribed(?int $value): void {
        $this->getBackingStore()->set('unsubscribed', $value);
    }

}
