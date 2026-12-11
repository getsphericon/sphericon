<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of how many Orders a Contact has: at least or at most `times`, over all time or within thelast `withinDays` days of their placement. "No Order in 90 days" is atMost 0 within 90 days, whicha Contact who never ordered also meets. A cancelled Order is not counted; a refunded one is, inany currency (ADR 0162).
*/
class OrderCountTestInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OrderCountTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OrderCountTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OrderCountTestInput {
        return new OrderCountTestInput();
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
            'line' => fn(ParseNode $n) => $o->setLine($n->getObjectValue([LineFilterInput::class, 'createFromDiscriminatorValue'])),
            'measure' => fn(ParseNode $n) => $o->setMeasure($n->getEnumValue(OrderCountTestInput_measure::class)),
            'operator' => fn(ParseNode $n) => $o->setOperator($n->getEnumValue(EventCountOperator::class)),
            'times' => fn(ParseNode $n) => $o->setTimes($n->getIntegerValue()),
            'withinDays' => fn(ParseNode $n) => $o->setWithinDays($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the line property value. Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the measure is taken over the Orders that pass, whole.
     * @return LineFilterInput|null
    */
    public function getLine(): ?LineFilterInput {
        $val = $this->getBackingStore()->get('line');
        if (is_null($val) || $val instanceof LineFilterInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'line'");
    }

    /**
     * Gets the measure property value. The measure property
     * @return OrderCountTestInput_measure|null
    */
    public function getMeasure(): ?OrderCountTestInput_measure {
        $val = $this->getBackingStore()->get('measure');
        if (is_null($val) || $val instanceof OrderCountTestInput_measure) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'measure'");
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
     * Gets the times property value. The bound: zero or more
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
     * Gets the withinDays property value. Count only the Orders placed in the last this many days; absent counts all time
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
        $writer->writeObjectValue('line', $this->getLine());
        $writer->writeEnumValue('measure', $this->getMeasure());
        $writer->writeEnumValue('operator', $this->getOperator());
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
     * Sets the line property value. Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the measure is taken over the Orders that pass, whole.
     * @param LineFilterInput|null $value Value to set for the line property.
    */
    public function setLine(?LineFilterInput $value): void {
        $this->getBackingStore()->set('line', $value);
    }

    /**
     * Sets the measure property value. The measure property
     * @param OrderCountTestInput_measure|null $value Value to set for the measure property.
    */
    public function setMeasure(?OrderCountTestInput_measure $value): void {
        $this->getBackingStore()->set('measure', $value);
    }

    /**
     * Sets the operator property value. How the count is bounded
     * @param EventCountOperator|null $value Value to set for the operator property.
    */
    public function setOperator(?EventCountOperator $value): void {
        $this->getBackingStore()->set('operator', $value);
    }

    /**
     * Sets the times property value. The bound: zero or more
     * @param int|null $value Value to set for the times property.
    */
    public function setTimes(?int $value): void {
        $this->getBackingStore()->set('times', $value);
    }

    /**
     * Sets the withinDays property value. Count only the Orders placed in the last this many days; absent counts all time
     * @param int|null $value Value to set for the withinDays property.
    */
    public function setWithinDays(?int $value): void {
        $this->getBackingStore()->set('withinDays', $value);
    }

}
