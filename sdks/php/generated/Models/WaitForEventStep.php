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
 * A Step that holds the Enrollment until what it awaits arrives or its timeout passes (ADR0124), then takes `arrived` or `timedOut`, or `unknown` when it waits for an open or a clickthat it cannot know of; the paths rejoin at the Step after it. An Event counts when one of itsmatchers matches it, its Condition, if any, holds for the Contact, and it is the Contact's,occurred at or after the moment the Enrollment reached the Step and no later than the timeout, andis neither a machine open or click, loaded history nor the Event thatbegan the Enrollment. One that occurred within the window but was recorded late is taken at thetimeout. An Event an exit or the goal matches ends the Enrollment instead.
*/
class WaitForEventStep implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitForEventStep and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitForEventStep
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitForEventStep {
        return new WaitForEventStep();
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
     * Gets the arrived property value. The path taken when what the Step awaits arrives in time
     * @return AutomationPath|null
    */
    public function getArrived(): ?AutomationPath {
        $val = $this->getBackingStore()->get('arrived');
        if (is_null($val) || $val instanceof AutomationPath) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'arrived'");
    }

    /**
     * Gets the awaits property value. What the Step waits for
     * @return WaitForEventAwaits|null
    */
    public function getAwaits(): ?WaitForEventAwaits {
        $val = $this->getBackingStore()->get('awaits');
        if (is_null($val) || $val instanceof WaitForEventAwaits) {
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
            'arrived' => fn(ParseNode $n) => $o->setArrived($n->getObjectValue([AutomationPath::class, 'createFromDiscriminatorValue'])),
            'awaits' => fn(ParseNode $n) => $o->setAwaits($n->getObjectValue([WaitForEventAwaits::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'name' => fn(ParseNode $n) => $o->setName($n->getStringValue()),
            'timedOut' => fn(ParseNode $n) => $o->setTimedOut($n->getObjectValue([AutomationPath::class, 'createFromDiscriminatorValue'])),
            'timeoutSeconds' => fn(ParseNode $n) => $o->setTimeoutSeconds($n->getIntegerValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(WaitForEventStep_type::class)),
            'unknown' => fn(ParseNode $n) => $o->setUnknown($n->getObjectValue([AutomationPath::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. The Step's id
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
     * Gets the name property value. The Step's name, fixed when it is created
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
     * @return AutomationPath|null
    */
    public function getTimedOut(): ?AutomationPath {
        $val = $this->getBackingStore()->get('timedOut');
        if (is_null($val) || $val instanceof AutomationPath) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'timedOut'");
    }

    /**
     * Gets the timeoutSeconds property value. How long the Step waits, in seconds from the moment the Enrollment reaches it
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
     * @return WaitForEventStep_type|null
    */
    public function getType(): ?WaitForEventStep_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof WaitForEventStep_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the unknown property value. The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened; never present when it waits for an Event
     * @return AutomationPath|null
    */
    public function getUnknown(): ?AutomationPath {
        $val = $this->getBackingStore()->get('unknown');
        if (is_null($val) || $val instanceof AutomationPath) {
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
     * Sets the arrived property value. The path taken when what the Step awaits arrives in time
     * @param AutomationPath|null $value Value to set for the arrived property.
    */
    public function setArrived(?AutomationPath $value): void {
        $this->getBackingStore()->set('arrived', $value);
    }

    /**
     * Sets the awaits property value. What the Step waits for
     * @param WaitForEventAwaits|null $value Value to set for the awaits property.
    */
    public function setAwaits(?WaitForEventAwaits $value): void {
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
     * Sets the id property value. The Step's id
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the name property value. The Step's name, fixed when it is created
     * @param string|null $value Value to set for the name property.
    */
    public function setName(?string $value): void {
        $this->getBackingStore()->set('name', $value);
    }

    /**
     * Sets the timedOut property value. The path taken when the timeout passes first
     * @param AutomationPath|null $value Value to set for the timedOut property.
    */
    public function setTimedOut(?AutomationPath $value): void {
        $this->getBackingStore()->set('timedOut', $value);
    }

    /**
     * Sets the timeoutSeconds property value. How long the Step waits, in seconds from the moment the Enrollment reaches it
     * @param int|null $value Value to set for the timeoutSeconds property.
    */
    public function setTimeoutSeconds(?int $value): void {
        $this->getBackingStore()->set('timeoutSeconds', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param WaitForEventStep_type|null $value Value to set for the type property.
    */
    public function setType(?WaitForEventStep_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the unknown property value. The path taken when the Step waits for an open or a click (`message`) and cannot know whetherone happened; never present when it waits for an Event
     * @param AutomationPath|null $value Value to set for the unknown property.
    */
    public function setUnknown(?AutomationPath $value): void {
        $this->getBackingStore()->set('unknown', $value);
    }

}
