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
 * A rate as the (numerator, denominator, rate) triple (ADR 0011). The rate is null when it isundefined: when the denominator is zero, and for the Complaint rate while its denominator isunder the volume floor (ADR 0185). An undefined rate is never reported as 0; the counts alwaysshow.
*/
class RateTriple implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RateTriple and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RateTriple
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RateTriple {
        return new RateTriple();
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
     * Gets the denominator property value. The population the rate is over
     * @return int|null
    */
    public function getDenominator(): ?int {
        $val = $this->getBackingStore()->get('denominator');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'denominator'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'denominator' => fn(ParseNode $n) => $o->setDenominator($n->getIntegerValue()),
            'numerator' => fn(ParseNode $n) => $o->setNumerator($n->getIntegerValue()),
            'rate' => fn(ParseNode $n) => $o->setRate($n->getObjectValue([RateTriple_rate::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the numerator property value. Events counted against the rate
     * @return int|null
    */
    public function getNumerator(): ?int {
        $val = $this->getBackingStore()->get('numerator');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'numerator'");
    }

    /**
     * Gets the rate property value. numerator / denominator, null when the rate is undefined, never reported as 0
     * @return RateTriple_rate|null
    */
    public function getRate(): ?RateTriple_rate {
        $val = $this->getBackingStore()->get('rate');
        if (is_null($val) || $val instanceof RateTriple_rate) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'rate'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('denominator', $this->getDenominator());
        $writer->writeIntegerValue('numerator', $this->getNumerator());
        $writer->writeObjectValue('rate', $this->getRate());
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
     * Sets the denominator property value. The population the rate is over
     * @param int|null $value Value to set for the denominator property.
    */
    public function setDenominator(?int $value): void {
        $this->getBackingStore()->set('denominator', $value);
    }

    /**
     * Sets the numerator property value. Events counted against the rate
     * @param int|null $value Value to set for the numerator property.
    */
    public function setNumerator(?int $value): void {
        $this->getBackingStore()->set('numerator', $value);
    }

    /**
     * Sets the rate property value. numerator / denominator, null when the rate is undefined, never reported as 0
     * @param RateTriple_rate|null $value Value to set for the rate property.
    */
    public function setRate(?RateTriple_rate $value): void {
        $this->getBackingStore()->set('rate', $value);
    }

}
