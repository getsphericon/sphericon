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
 * A Sending domain over a limit of the deliverability warning (ADR 0273): at least 10 hardbounces that are at least 5% of what it sent, or a Complaint rate of 0.1% where it is defined,over the last 7 days. Computed live, never stored.
*/
class AbuseWarning implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AbuseWarning and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AbuseWarning
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AbuseWarning {
        return new AbuseWarning();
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
     * Gets the count property value. The hard bounces, or the complaints, behind the rate
     * @return int|null
    */
    public function getCount(): ?int {
        $val = $this->getBackingStore()->get('count');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'count'");
    }

    /**
     * Gets the domain property value. The Sending domain over the limit
     * @return string|null
    */
    public function getDomain(): ?string {
        $val = $this->getBackingStore()->get('domain');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'domain'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'count' => fn(ParseNode $n) => $o->setCount($n->getIntegerValue()),
            'domain' => fn(ParseNode $n) => $o->setDomain($n->getStringValue()),
            'metric' => fn(ParseNode $n) => $o->setMetric($n->getEnumValue(AbuseMetric::class)),
            'rate' => fn(ParseNode $n) => $o->setRate($n->getFloatValue()),
            'total' => fn(ParseNode $n) => $o->setTotal($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the metric property value. Which rate is over
     * @return AbuseMetric|null
    */
    public function getMetric(): ?AbuseMetric {
        $val = $this->getBackingStore()->get('metric');
        if (is_null($val) || $val instanceof AbuseMetric) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'metric'");
    }

    /**
     * Gets the rate property value. The rate, 0–1
     * @return float|null
    */
    public function getRate(): ?float {
        $val = $this->getBackingStore()->get('rate');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'rate'");
    }

    /**
     * Gets the total property value. What the rate is over: the messages sent, or the deliveries to the Mailbox providers thatreport complaints
     * @return int|null
    */
    public function getTotal(): ?int {
        $val = $this->getBackingStore()->get('total');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'total'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('count', $this->getCount());
        $writer->writeStringValue('domain', $this->getDomain());
        $writer->writeEnumValue('metric', $this->getMetric());
        $writer->writeFloatValue('rate', $this->getRate());
        $writer->writeIntegerValue('total', $this->getTotal());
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
     * Sets the count property value. The hard bounces, or the complaints, behind the rate
     * @param int|null $value Value to set for the count property.
    */
    public function setCount(?int $value): void {
        $this->getBackingStore()->set('count', $value);
    }

    /**
     * Sets the domain property value. The Sending domain over the limit
     * @param string|null $value Value to set for the domain property.
    */
    public function setDomain(?string $value): void {
        $this->getBackingStore()->set('domain', $value);
    }

    /**
     * Sets the metric property value. Which rate is over
     * @param AbuseMetric|null $value Value to set for the metric property.
    */
    public function setMetric(?AbuseMetric $value): void {
        $this->getBackingStore()->set('metric', $value);
    }

    /**
     * Sets the rate property value. The rate, 0–1
     * @param float|null $value Value to set for the rate property.
    */
    public function setRate(?float $value): void {
        $this->getBackingStore()->set('rate', $value);
    }

    /**
     * Sets the total property value. What the rate is over: the messages sent, or the deliveries to the Mailbox providers thatreport complaints
     * @param int|null $value Value to set for the total property.
    */
    public function setTotal(?int $value): void {
        $this->getBackingStore()->set('total', $value);
    }

}
