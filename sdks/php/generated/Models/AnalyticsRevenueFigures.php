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
 * The revenue of the Orders the Workspace sent, over some Report days, in the minor unit of theReporting currency (cents for USD). Each sale, refund and cancellation counts on the day ithappened. Orders in another currency are in no figure.
*/
class AnalyticsRevenueFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AnalyticsRevenueFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AnalyticsRevenueFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AnalyticsRevenueFigures {
        return new AnalyticsRevenueFigures();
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
     * Gets the attributedOrders property value. The part of `orders` credited to a Broadcast or an Automation
     * @return int|null
    */
    public function getAttributedOrders(): ?int {
        $val = $this->getBackingStore()->get('attributedOrders');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attributedOrders'");
    }

    /**
     * Gets the attributedRevenue property value. The part of `revenue` from Orders credited to a click of a Broadcast's or an Automation's message
     * @return int|null
    */
    public function getAttributedRevenue(): ?int {
        $val = $this->getBackingStore()->get('attributedRevenue');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attributedRevenue'");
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
            'attributedOrders' => fn(ParseNode $n) => $o->setAttributedOrders($n->getIntegerValue()),
            'attributedRevenue' => fn(ParseNode $n) => $o->setAttributedRevenue($n->getIntegerValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'orders' => fn(ParseNode $n) => $o->setOrders($n->getIntegerValue()),
            'revenue' => fn(ParseNode $n) => $o->setRevenue($n->getIntegerValue()),
            'to' => fn(ParseNode $n) => $o->setTo($n->getStringValue()),
        ];
    }

    /**
     * Gets the from property value. The first Report day, `YYYY-MM-DD`
     * @return string|null
    */
    public function getFrom(): ?string {
        $val = $this->getBackingStore()->get('from');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'from'");
    }

    /**
     * Gets the orders property value. Orders completed
     * @return int|null
    */
    public function getOrders(): ?int {
        $val = $this->getBackingStore()->get('orders');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orders'");
    }

    /**
     * Gets the revenue property value. Net revenue of every Order, whether or not a message led to it
     * @return int|null
    */
    public function getRevenue(): ?int {
        $val = $this->getBackingStore()->get('revenue');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revenue'");
    }

    /**
     * Gets the to property value. The last Report day, included
     * @return string|null
    */
    public function getTo(): ?string {
        $val = $this->getBackingStore()->get('to');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'to'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('attributedOrders', $this->getAttributedOrders());
        $writer->writeIntegerValue('attributedRevenue', $this->getAttributedRevenue());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeIntegerValue('orders', $this->getOrders());
        $writer->writeIntegerValue('revenue', $this->getRevenue());
        $writer->writeStringValue('to', $this->getTo());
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
     * Sets the attributedOrders property value. The part of `orders` credited to a Broadcast or an Automation
     * @param int|null $value Value to set for the attributedOrders property.
    */
    public function setAttributedOrders(?int $value): void {
        $this->getBackingStore()->set('attributedOrders', $value);
    }

    /**
     * Sets the attributedRevenue property value. The part of `revenue` from Orders credited to a click of a Broadcast's or an Automation's message
     * @param int|null $value Value to set for the attributedRevenue property.
    */
    public function setAttributedRevenue(?int $value): void {
        $this->getBackingStore()->set('attributedRevenue', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the from property value. The first Report day, `YYYY-MM-DD`
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the orders property value. Orders completed
     * @param int|null $value Value to set for the orders property.
    */
    public function setOrders(?int $value): void {
        $this->getBackingStore()->set('orders', $value);
    }

    /**
     * Sets the revenue property value. Net revenue of every Order, whether or not a message led to it
     * @param int|null $value Value to set for the revenue property.
    */
    public function setRevenue(?int $value): void {
        $this->getBackingStore()->set('revenue', $value);
    }

    /**
     * Sets the to property value. The last Report day, included
     * @param string|null $value Value to set for the to property.
    */
    public function setTo(?string $value): void {
        $this->getBackingStore()->set('to', $value);
    }

}
