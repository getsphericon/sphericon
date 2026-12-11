<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of the net revenue of a Contact's Orders in one currency: at least or at most `amount`,over all time or within the last `withinDays` days of their placement. It sums the net revenue ofthe Orders in `currency` only, which an Order's refunds and cancellation already lower, a refundmade after the window included; nothing is converted, and the Workspace's reporting currency isnot read (ADR 0162).
*/
class OrderRevenueTestInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OrderRevenueTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OrderRevenueTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OrderRevenueTestInput {
        return new OrderRevenueTestInput();
    }

    /**
     * Gets the amount property value. The bound in the minor unit of `currency` (cents for USD, whole yen for JPY): zero or more
     * @return int|null
    */
    public function getAmount(): ?int {
        $val = $this->getBackingStore()->get('amount');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'amount'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the currency property value. The currency of the Orders summed and of the bound
     * @return string|null
    */
    public function getCurrency(): ?string {
        $val = $this->getBackingStore()->get('currency');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'currency'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'amount' => fn(ParseNode $n) => $o->setAmount($n->getIntegerValue()),
            'currency' => fn(ParseNode $n) => $o->setCurrency($n->getStringValue()),
            'line' => fn(ParseNode $n) => $o->setLine($n->getObjectValue([LineFilterInput::class, 'createFromDiscriminatorValue'])),
            'measure' => fn(ParseNode $n) => $o->setMeasure($n->getEnumValue(OrderRevenueTestInput_measure::class)),
            'operator' => fn(ParseNode $n) => $o->setOperator($n->getEnumValue(EventCountOperator::class)),
            'withinDays' => fn(ParseNode $n) => $o->setWithinDays($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the line property value. Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the revenue is the whole net revenue of the Orders that pass, never the lines' amounts.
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
     * @return OrderRevenueTestInput_measure|null
    */
    public function getMeasure(): ?OrderRevenueTestInput_measure {
        $val = $this->getBackingStore()->get('measure');
        if (is_null($val) || $val instanceof OrderRevenueTestInput_measure) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'measure'");
    }

    /**
     * Gets the operator property value. How the revenue is bounded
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
     * Gets the withinDays property value. Sum only the Orders placed in the last this many days; absent sums all time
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
        $writer->writeIntegerValue('amount', $this->getAmount());
        $writer->writeStringValue('currency', $this->getCurrency());
        $writer->writeObjectValue('line', $this->getLine());
        $writer->writeEnumValue('measure', $this->getMeasure());
        $writer->writeEnumValue('operator', $this->getOperator());
        $writer->writeIntegerValue('withinDays', $this->getWithinDays());
    }

    /**
     * Sets the amount property value. The bound in the minor unit of `currency` (cents for USD, whole yen for JPY): zero or more
     * @param int|null $value Value to set for the amount property.
    */
    public function setAmount(?int $value): void {
        $this->getBackingStore()->set('amount', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the currency property value. The currency of the Orders summed and of the bound
     * @param string|null $value Value to set for the currency property.
    */
    public function setCurrency(?string $value): void {
        $this->getBackingStore()->set('currency', $value);
    }

    /**
     * Sets the line property value. Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the revenue is the whole net revenue of the Orders that pass, never the lines' amounts.
     * @param LineFilterInput|null $value Value to set for the line property.
    */
    public function setLine(?LineFilterInput $value): void {
        $this->getBackingStore()->set('line', $value);
    }

    /**
     * Sets the measure property value. The measure property
     * @param OrderRevenueTestInput_measure|null $value Value to set for the measure property.
    */
    public function setMeasure(?OrderRevenueTestInput_measure $value): void {
        $this->getBackingStore()->set('measure', $value);
    }

    /**
     * Sets the operator property value. How the revenue is bounded
     * @param EventCountOperator|null $value Value to set for the operator property.
    */
    public function setOperator(?EventCountOperator $value): void {
        $this->getBackingStore()->set('operator', $value);
    }

    /**
     * Sets the withinDays property value. Sum only the Orders placed in the last this many days; absent sums all time
     * @param int|null $value Value to set for the withinDays property.
    */
    public function setWithinDays(?int $value): void {
        $this->getBackingStore()->set('withinDays', $value);
    }

}
