<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A count of how many times a Contact performed an Event action, over all time or within thelast `withinDays` days, of the Events that pass its `filter` (ADR 0153). Performed is atLeast 1,not performed is atMost 0; "exactly" is a group of both. Engagement Events made by software(machine opens and clicks) are not counted. All time is every Event the Contact ever recorded(ADR 0215).
*/
class EventLeafInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventLeafInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventLeafInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventLeafInput {
        return new EventLeafInput();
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
            'filter' => fn(ParseNode $n) => $o->setFilter($n->getObjectValue([EventFilterInput::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(EventLeafInput_kind::class)),
            'operator' => fn(ParseNode $n) => $o->setOperator($n->getEnumValue(EventCountOperator::class)),
            'selection' => fn(ParseNode $n) => $o->setSelection($n->getObjectValue([EventCountSelectionInput::class, 'createFromDiscriminatorValue'])),
            'times' => fn(ParseNode $n) => $o->setTimes($n->getIntegerValue()),
            'withinDays' => fn(ParseNode $n) => $o->setWithinDays($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the filter property value. Count only the Events whose properties pass these tests, as an Event matcher's filter does;absent, every Event of the action counts. On a message's sent, delivery and engagement Eventsit may name the Broadcast or Automation that sent the message (`sentBy`). The `tag` ofcontact.tagged and contact.untagged and the `customFieldKey` of contact.field_changed, tested by eq or neq,name a Tag or Custom field, which is then kept from removal while the Condition names it.
     * @return EventFilterInput|null
    */
    public function getFilter(): ?EventFilterInput {
        $val = $this->getBackingStore()->get('filter');
        if (is_null($val) || $val instanceof EventFilterInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'filter'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return EventLeafInput_kind|null
    */
    public function getKind(): ?EventLeafInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof EventLeafInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the operator property value. How the count is bounded
     * @return EventCountOperator|null
    */
    public function getOperator(): ?EventCountOperator {
        $val = $this->getBackingStore()->get('operator');
        if (is_null($val) || $val instanceof EventCountOperator) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'operator'");
    }

    /**
     * Gets the selection property value. The Event action and applicable Channels counted
     * @return EventCountSelectionInput|null
    */
    public function getSelection(): ?EventCountSelectionInput {
        $val = $this->getBackingStore()->get('selection');
        if (is_null($val) || $val instanceof EventCountSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'selection'");
    }

    /**
     * Gets the times property value. The bound: atLeast takes 1 or more, atMost 0 or more
     * @return int|null
    */
    public function getTimes(): ?int {
        $val = $this->getBackingStore()->get('times');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'times'");
    }

    /**
     * Gets the withinDays property value. Count only the Events of the last this many days; absent counts all time
     * @return int|null
    */
    public function getWithinDays(): ?int {
        $val = $this->getBackingStore()->get('withinDays');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'withinDays'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('filter', $this->getFilter());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeEnumValue('operator', $this->getOperator());
        $writer->writeObjectValue('selection', $this->getSelection());
        $writer->writeIntegerValue('times', $this->getTimes());
        $writer->writeIntegerValue('withinDays', $this->getWithinDays());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the filter property value. Count only the Events whose properties pass these tests, as an Event matcher's filter does;absent, every Event of the action counts. On a message's sent, delivery and engagement Eventsit may name the Broadcast or Automation that sent the message (`sentBy`). The `tag` ofcontact.tagged and contact.untagged and the `customFieldKey` of contact.field_changed, tested by eq or neq,name a Tag or Custom field, which is then kept from removal while the Condition names it.
     * @param EventFilterInput|null $value Value to set for the filter property.
    */
    public function setFilter(?EventFilterInput $value): void {
        $this->getBackingStore()->set('filter', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param EventLeafInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?EventLeafInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the operator property value. How the count is bounded
     * @param EventCountOperator|null $value Value to set for the operator property.
    */
    public function setOperator(?EventCountOperator $value): void {
        $this->getBackingStore()->set('operator', $value);
    }

    /**
     * Sets the selection property value. The Event action and applicable Channels counted
     * @param EventCountSelectionInput|null $value Value to set for the selection property.
    */
    public function setSelection(?EventCountSelectionInput $value): void {
        $this->getBackingStore()->set('selection', $value);
    }

    /**
     * Sets the times property value. The bound: atLeast takes 1 or more, atMost 0 or more
     * @param int|null $value Value to set for the times property.
    */
    public function setTimes(?int $value): void {
        $this->getBackingStore()->set('times', $value);
    }

    /**
     * Sets the withinDays property value. Count only the Events of the last this many days; absent counts all time
     * @param int|null $value Value to set for the withinDays property.
    */
    public function setWithinDays(?int $value): void {
        $this->getBackingStore()->set('withinDays', $value);
    }

}
