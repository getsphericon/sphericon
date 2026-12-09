<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of a Contact's Engagement tracking consent against a state. eq holds where the consentreads as `value`; neq holds everywhere else, where none is recorded included, so a test and itsnegation split every Contact.
*/
class EngagementTrackingStateTestInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EngagementTrackingStateTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EngagementTrackingStateTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EngagementTrackingStateTestInput {
        return new EngagementTrackingStateTestInput();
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(EngagementTrackingStateTestInput_kind::class)),
            'operator' => fn(ParseNode $n) => $o->setOperator($n->getEnumValue(StateOperator::class)),
            'value' => fn(ParseNode $n) => $o->setValue($n->getEnumValue(EngagementTrackingState::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return EngagementTrackingStateTestInput_kind|null
    */
    public function getKind(): ?EngagementTrackingStateTestInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof EngagementTrackingStateTestInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the operator property value. Whether the consent reads as the state, or does not
     * @return StateOperator|null
    */
    public function getOperator(): ?StateOperator {
        $val = $this->getBackingStore()->get('operator');
        if (is_null($val) || $val instanceof StateOperator) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'operator'");
    }

    /**
     * Gets the value property value. The state compared with
     * @return EngagementTrackingState|null
    */
    public function getValue(): ?EngagementTrackingState {
        $val = $this->getBackingStore()->get('value');
        if (is_null($val) || $val instanceof EngagementTrackingState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'value'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeEnumValue('operator', $this->getOperator());
        $writer->writeEnumValue('value', $this->getValue());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the kind property value. The kind property
     * @param EngagementTrackingStateTestInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?EngagementTrackingStateTestInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the operator property value. Whether the consent reads as the state, or does not
     * @param StateOperator|null $value Value to set for the operator property.
    */
    public function setOperator(?StateOperator $value): void {
        $this->getBackingStore()->set('operator', $value);
    }

    /**
     * Sets the value property value. The state compared with
     * @param EngagementTrackingState|null $value Value to set for the value property.
    */
    public function setValue(?EngagementTrackingState $value): void {
        $this->getBackingStore()->set('value', $value);
    }

}
