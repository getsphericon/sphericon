<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Step that records an opt-out, as a request writes it. It is checked when saved as the API's create of an Unsubscribe is: `sms` and `telegram` take `everything` only, `email` takes `everything`, `broadcasts` or an Automation of the Workspace, archived or not.
*/
class RecordOptOutStepInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RecordOptOutStepInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RecordOptOutStepInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RecordOptOutStepInput {
        return new RecordOptOutStepInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel whose Destination opts out
     * @return ChannelStateChannel|null
    */
    public function getChannel(): ?ChannelStateChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof ChannelStateChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(ChannelStateChannel::class)),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getObjectValue([SendingSourceInput::class, 'createFromDiscriminatorValue'])),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(RecordOptOutStepInput_type::class)),
        ];
    }

    /**
     * Gets the id property value. The Step's id; omitted, the Step is given one
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the sendingSource property value. What the Contact leaves
     * @return SendingSourceInput|null
    */
    public function getSendingSource(): ?SendingSourceInput {
        $val = $this->getBackingStore()->get('sendingSource');
        if (is_null($val) || $val instanceof SendingSourceInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingSource'");
    }

    /**
     * Gets the type property value. The type property
     * @return RecordOptOutStepInput_type|null
    */
    public function getType(): ?RecordOptOutStepInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof RecordOptOutStepInput_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('sendingSource', $this->getSendingSource());
        $writer->writeEnumValue('type', $this->getType());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel whose Destination opts out
     * @param ChannelStateChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?ChannelStateChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the id property value. The Step's id; omitted, the Step is given one
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the sendingSource property value. What the Contact leaves
     * @param SendingSourceInput|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?SendingSourceInput $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param RecordOptOutStepInput_type|null $value Value to set for the type property.
    */
    public function setType(?RecordOptOutStepInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}
