<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Wait for event, as a request writes it
*/
class WaitForEventStepInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitForEventStepInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitForEventStepInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitForEventStepInput {
        return new WaitForEventStepInput();
    }

    /**
     * Gets the arrived property value. The path taken when what the Step awaits arrives in time
     * @return AutomationPathInput|null
    */
    public function getArrived(): ?AutomationPathInput {
        $val = $this->getBackingStore()->get('arrived');
        if (is_null($val) || $val instanceof AutomationPathInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'arrived'");
    }

    /**
     * Gets the awaits property value. What the Step waits for
     * @return WaitForEventAwaitsInput|null
    */
    public function getAwaits(): ?WaitForEventAwaitsInput {
        $val = $this->getBackingStore()->get('awaits');
        if (is_null($val) || $val instanceof WaitForEventAwaitsInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'awaits'");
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
            'arrived' => fn(ParseNode $n) => $o->setArrived($n->getObjectValue([AutomationPathInput::class, 'createFromDiscriminatorValue'])),
            'awaits' => fn(ParseNode $n) => $o->setAwaits($n->getObjectValue([WaitForEventAwaitsInput::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'timedOut' => fn(ParseNode $n) => $o->setTimedOut($n->getObjectValue([AutomationPathInput::class, 'createFromDiscriminatorValue'])),
            'timeoutSeconds' => fn(ParseNode $n) => $o->setTimeoutSeconds($n->getIntegerValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(WaitForEventStepInput_type::class)),
            'unknown' => fn(ParseNode $n) => $o->setUnknown($n->getObjectValue([AutomationPathInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. The Step's id; omitted, the Step is given one. A Step saved before keeps its name: send itsid back, since a save that gives a name another Step id of the Automation holds, in anyversion, is refused, naming the Step.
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
     * Gets the name property value. The Step's name, fixed when it is created: a save that renames the Step, or gives two Wait forevent Steps of the Automation the same name, is refused, naming the Step
     * @return string|null
    */
    public function getName(): ?string {
        $val = $this->getBackingStore()->get('name');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'name'");
    }

    /**
     * Gets the timedOut property value. The path taken when the timeout passes first
     * @return AutomationPathInput|null
    */
    public function getTimedOut(): ?AutomationPathInput {
        $val = $this->getBackingStore()->get('timedOut');
        if (is_null($val) || $val instanceof AutomationPathInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'timedOut'");
    }

    /**
     * Gets the timeoutSeconds property value. How long the Step waits, in seconds, as a wait's delay is: at least one
     * @return int|null
    */
    public function getTimeoutSeconds(): ?int {
        $val = $this->getBackingStore()->get('timeoutSeconds');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'timeoutSeconds'");
    }

    /**
     * Gets the type property value. The type property
     * @return WaitForEventStepInput_type|null
    */
    public function getType(): ?WaitForEventStepInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof WaitForEventStepInput_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the unknown property value. The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened. Publish refuses a Wait for event on a message without it, and a save refuses iton a Wait for event on an Event.
     * @return AutomationPathInput|null
    */
    public function getUnknown(): ?AutomationPathInput {
        $val = $this->getBackingStore()->get('unknown');
        if (is_null($val) || $val instanceof AutomationPathInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unknown'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('arrived', $this->getArrived());
        $writer->writeObjectValue('awaits', $this->getAwaits());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('name', $this->getName());
        $writer->writeObjectValue('timedOut', $this->getTimedOut());
        $writer->writeIntegerValue('timeoutSeconds', $this->getTimeoutSeconds());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeObjectValue('unknown', $this->getUnknown());
    }

    /**
     * Sets the arrived property value. The path taken when what the Step awaits arrives in time
     * @param AutomationPathInput|null $value Value to set for the arrived property.
    */
    public function setArrived(?AutomationPathInput $value): void {
        $this->getBackingStore()->set('arrived', $value);
    }

    /**
     * Sets the awaits property value. What the Step waits for
     * @param WaitForEventAwaitsInput|null $value Value to set for the awaits property.
    */
    public function setAwaits(?WaitForEventAwaitsInput $value): void {
        $this->getBackingStore()->set('awaits', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the id property value. The Step's id; omitted, the Step is given one. A Step saved before keeps its name: send itsid back, since a save that gives a name another Step id of the Automation holds, in anyversion, is refused, naming the Step.
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the name property value. The Step's name, fixed when it is created: a save that renames the Step, or gives two Wait forevent Steps of the Automation the same name, is refused, naming the Step
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the timedOut property value. The path taken when the timeout passes first
     * @param AutomationPathInput|null $value Value to set for the timedOut property.
    */
    public function setTimedOut(?AutomationPathInput $value): void {
        $this->getBackingStore()->set('timedOut', $value);
    }

    /**
     * Sets the timeoutSeconds property value. How long the Step waits, in seconds, as a wait's delay is: at least one
     * @param int|null $value Value to set for the timeoutSeconds property.
    */
    public function setTimeoutSeconds(?int $value): void {
        $this->getBackingStore()->set('timeoutSeconds', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param WaitForEventStepInput_type|null $value Value to set for the type property.
    */
    public function setType(?WaitForEventStepInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the unknown property value. The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened. Publish refuses a Wait for event on a message without it, and a save refuses iton a Wait for event on an Event.
     * @param AutomationPathInput|null $value Value to set for the unknown property.
    */
    public function setUnknown(?AutomationPathInput $value): void {
        $this->getBackingStore()->set('unknown', $value);
    }

}
