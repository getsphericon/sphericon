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
 * A test of when a Contact's last Order was placed: a Contact with no Order, or only cancelledones, matches none of them (ADR 0162)
*/
class OrderLastTest implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OrderLastTest and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OrderLastTest
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OrderLastTest {
        return new OrderLastTest();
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'line' => fn(ParseNode $n) => $o->setLine($n->getObjectValue([LineFilter::class, 'createFromDiscriminatorValue'])),
            'measure' => fn(ParseNode $n) => $o->setMeasure($n->getEnumValue(OrderLastTest_measure::class)),
            'when' => fn(ParseNode $n) => $o->setWhen($n->getObjectValue([OrderLastWhen::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the line property value. Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the last Order is the last of those that pass.
     * @return LineFilter|null
    */
    public function getLine(): ?LineFilter {
        $val = $this->getBackingStore()->get('line');
        if (is_null($val) || $val instanceof LineFilter) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'line'");
    }

    /**
     * Gets the measure property value. The measure property
     * @return OrderLastTest_measure|null
    */
    public function getMeasure(): ?OrderLastTest_measure {
        $val = $this->getBackingStore()->get('measure');
        if (is_null($val) || $val instanceof OrderLastTest_measure) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'measure'");
    }

    /**
     * Gets the when property value. Before or after a moment, or within the last days, of the placement of the last Order
     * @return OrderLastWhen|null
    */
    public function getWhen(): ?OrderLastWhen {
        $val = $this->getBackingStore()->get('when');
        if (is_null($val) || $val instanceof OrderLastWhen) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'when'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('line', $this->getLine());
        $writer->writeEnumValue('measure', $this->getMeasure());
        $writer->writeObjectValue('when', $this->getWhen());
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
     * Sets the line property value. Narrow the Orders to those with a line matching this filter on the line's keys: `product_id`,`sku`, `name`, `category`, `brand`, `variant`, `quantity` and `price` (ADR 0162, ADR 0180). AnOrder without lines matches none; the last Order is the last of those that pass.
     * @param LineFilter|null $value Value to set for the line property.
    */
    public function setLine(?LineFilter $value): void {
        $this->getBackingStore()->set('line', $value);
    }

    /**
     * Sets the measure property value. The measure property
     * @param OrderLastTest_measure|null $value Value to set for the measure property.
    */
    public function setMeasure(?OrderLastTest_measure $value): void {
        $this->getBackingStore()->set('measure', $value);
    }

    /**
     * Sets the when property value. Before or after a moment, or within the last days, of the placement of the last Order
     * @param OrderLastWhen|null $value Value to set for the when property.
    */
    public function setWhen(?OrderLastWhen $value): void {
        $this->getBackingStore()->set('when', $value);
    }

}
