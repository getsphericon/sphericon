<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A Wait for event waits for an Event one of its Event matchers matches, as a request writes it
*/
class AwaitedEventInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AwaitedEventInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AwaitedEventInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AwaitedEventInput {
        return new AwaitedEventInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the condition property value. The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled, read on the Contact's live data; false and unknown leave the Enrollment waiting.Omitted, every matching Event arrives.
     * @return WaitForEventConditionInput|null
    */
    public function getCondition(): ?WaitForEventConditionInput {
        $val = $this->getBackingStore()->get('condition');
        if (is_null($val) || $val instanceof WaitForEventConditionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'condition'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'condition' => fn(ParseNode $n) => $o->setCondition($n->getObjectValue([WaitForEventConditionInput::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AwaitedEventInput_kind::class)),
            'matchers' => fn(ParseNode $n) => $o->setMatchers($n->getCollectionOfObjectValues([WaitEventMatcherInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return AwaitedEventInput_kind|null
    */
    public function getKind(): ?AwaitedEventInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AwaitedEventInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the matchers property value. The Event matchers it waits for, at least one, none twice: an Event of a matcher's action whoseproperties pass its filter. A matcher on an action an exit or the goal of the version matcheswith no filter refuses the save, naming the Step: that Event would end the enrollment, nevertake `arrived`.
     * @return array<WaitEventMatcherInput>|null
    */
    public function getMatchers(): ?array {
        $val = $this->getBackingStore()->get('matchers');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, WaitEventMatcherInput::class);
            /** @var array<WaitEventMatcherInput>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'matchers'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('condition', $this->getCondition());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeCollectionOfObjectValues('matchers', $this->getMatchers());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the condition property value. The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled, read on the Contact's live data; false and unknown leave the Enrollment waiting.Omitted, every matching Event arrives.
     * @param WaitForEventConditionInput|null $value Value to set for the condition property.
    */
    public function setCondition(?WaitForEventConditionInput $value): void {
        $this->getBackingStore()->set('condition', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param AwaitedEventInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?AwaitedEventInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the matchers property value. The Event matchers it waits for, at least one, none twice: an Event of a matcher's action whoseproperties pass its filter. A matcher on an action an exit or the goal of the version matcheswith no filter refuses the save, naming the Step: that Event would end the enrollment, nevertake `arrived`.
     * @param array<WaitEventMatcherInput>|null $value Value to set for the matchers property.
    */
    public function setMatchers(?array $value): void {
        $this->getBackingStore()->set('matchers', $value);
    }

}
