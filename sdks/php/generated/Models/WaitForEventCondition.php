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
 * A Wait for event's Condition (ADR 0124, ADR 0180): the tree of tests the Contact, on its livedata when the awaited Event is handled, and the Event the Enrollment began with match. An Eventits matcher matches arrives only when the Condition holds; false and unknown leave theEnrollment waiting.
*/
class WaitForEventCondition implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitForEventCondition and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitForEventCondition
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitForEventCondition {
        return new WaitForEventCondition();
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
     * Gets the combinator property value. How the entries combine
     * @return ConditionCombinator|null
    */
    public function getCombinator(): ?ConditionCombinator {
        $val = $this->getBackingStore()->get('combinator');
        if (is_null($val) || $val instanceof ConditionCombinator) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'combinator'");
    }

    /**
     * Gets the entries property value. The group's tests and nested groups
     * @return array<WaitForEventConditionNode>|null
    */
    public function getEntries(): ?array {
        $val = $this->getBackingStore()->get('entries');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, WaitForEventConditionNode::class);
            /** @var array<WaitForEventConditionNode>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'entries'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'combinator' => fn(ParseNode $n) => $o->setCombinator($n->getEnumValue(ConditionCombinator::class)),
            'entries' => fn(ParseNode $n) => $o->setEntries($n->getCollectionOfObjectValues([WaitForEventConditionNode::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(WaitForEventCondition_kind::class)),
            'not' => fn(ParseNode $n) => $o->setNot($n->getBooleanValue()),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return WaitForEventCondition_kind|null
    */
    public function getKind(): ?WaitForEventCondition_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof WaitForEventCondition_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the not property value. Negate the whole group
     * @return bool|null
    */
    public function getNot(): ?bool {
        $val = $this->getBackingStore()->get('not');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'not'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('combinator', $this->getCombinator());
        $writer->writeCollectionOfObjectValues('entries', $this->getEntries());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeBooleanValue('not', $this->getNot());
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
     * Sets the combinator property value. How the entries combine
     * @param ConditionCombinator|null $value Value to set for the combinator property.
    */
    public function setCombinator(?ConditionCombinator $value): void {
        $this->getBackingStore()->set('combinator', $value);
    }

    /**
     * Sets the entries property value. The group's tests and nested groups
     * @param array<WaitForEventConditionNode>|null $value Value to set for the entries property.
    */
    public function setEntries(?array $value): void {
        $this->getBackingStore()->set('entries', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param WaitForEventCondition_kind|null $value Value to set for the kind property.
    */
    public function setKind(?WaitForEventCondition_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the not property value. Negate the whole group
     * @param bool|null $value Value to set for the not property.
    */
    public function setNot(?bool $value): void {
        $this->getBackingStore()->set('not', $value);
    }

}
