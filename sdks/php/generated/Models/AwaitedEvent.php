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
 * A Wait for event waits for an Event one of its Event matchers matches, on the Contact itsCondition, if any, holds for (ADR 0124, ADR 0180)
*/
class AwaitedEvent implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AwaitedEvent and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AwaitedEvent
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AwaitedEvent {
        return new AwaitedEvent();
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
     * Gets the condition property value. The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled; absent, every matching Event arrives
     * @return WaitForEventCondition|null
    */
    public function getCondition(): ?WaitForEventCondition {
        $val = $this->getBackingStore()->get('condition');
        if (is_null($val) || $val instanceof WaitForEventCondition) {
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
            'condition' => fn(ParseNode $n) => $o->setCondition($n->getObjectValue([WaitForEventCondition::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(AwaitedEvent_kind::class)),
            'matchers' => fn(ParseNode $n) => $o->setMatchers($n->getCollectionOfObjectValues([WaitEventMatcher::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return AwaitedEvent_kind|null
    */
    public function getKind(): ?AwaitedEvent_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof AwaitedEvent_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the matchers property value. The Event matchers it waits for: an Event of a matcher's action whose properties pass itsfilter
     * @return array<WaitEventMatcher>|null
    */
    public function getMatchers(): ?array {
        $val = $this->getBackingStore()->get('matchers');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, WaitEventMatcher::class);
            /** @var array<WaitEventMatcher>|null $val */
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
     * Sets the condition property value. The tests the Contact and the Event the Enrollment began with must pass when the Event ishandled; absent, every matching Event arrives
     * @param WaitForEventCondition|null $value Value to set for the condition property.
    */
    public function setCondition(?WaitForEventCondition $value): void {
        $this->getBackingStore()->set('condition', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param AwaitedEvent_kind|null $value Value to set for the kind property.
    */
    public function setKind(?AwaitedEvent_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the matchers property value. The Event matchers it waits for: an Event of a matcher's action whose properties pass itsfilter
     * @param array<WaitEventMatcher>|null $value Value to set for the matchers property.
    */
    public function setMatchers(?array $value): void {
        $this->getBackingStore()->set('matchers', $value);
    }

}
