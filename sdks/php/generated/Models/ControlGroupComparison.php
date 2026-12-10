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
 * One figure of a Control group period, for the Control group and for the rest of the Contacts:the difference is the rest's minus the Control group's, which is what the marketing adds, withits 95% confidence interval
*/
class ControlGroupComparison implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ControlGroupComparison and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ControlGroupComparison
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ControlGroupComparison {
        return new ControlGroupComparison();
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
     * Gets the controlGroup property value. The figure over the Contacts of the Control group
     * @return float|null
    */
    public function getControlGroup(): ?float {
        $val = $this->getBackingStore()->get('controlGroup');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'controlGroup'");
    }

    /**
     * Gets the difference property value. `rest` minus `controlGroup`
     * @return float|null
    */
    public function getDifference(): ?float {
        $val = $this->getBackingStore()->get('difference');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'difference'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'controlGroup' => fn(ParseNode $n) => $o->setControlGroup($n->getFloatValue()),
            'difference' => fn(ParseNode $n) => $o->setDifference($n->getFloatValue()),
            'lower' => fn(ParseNode $n) => $o->setLower($n->getObjectValue([ControlGroupComparison_lower::class, 'createFromDiscriminatorValue'])),
            'rest' => fn(ParseNode $n) => $o->setRest($n->getFloatValue()),
            'upper' => fn(ParseNode $n) => $o->setUpper($n->getObjectValue([ControlGroupComparison_upper::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the lower property value. The lower end of the difference's 95% confidence interval; null while either group has fewerthan two Contacts
     * @return ControlGroupComparison_lower|null
    */
    public function getLower(): ?ControlGroupComparison_lower {
        $val = $this->getBackingStore()->get('lower');
        if (is_null($val) || $val instanceof ControlGroupComparison_lower) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lower'");
    }

    /**
     * Gets the rest property value. The figure over every other Contact
     * @return float|null
    */
    public function getRest(): ?float {
        $val = $this->getBackingStore()->get('rest');
        if (is_null($val) || is_float($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'rest'");
    }

    /**
     * Gets the upper property value. The upper end of the difference's 95% confidence interval; null while either group has fewerthan two Contacts
     * @return ControlGroupComparison_upper|null
    */
    public function getUpper(): ?ControlGroupComparison_upper {
        $val = $this->getBackingStore()->get('upper');
        if (is_null($val) || $val instanceof ControlGroupComparison_upper) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'upper'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeFloatValue('controlGroup', $this->getControlGroup());
        $writer->writeFloatValue('difference', $this->getDifference());
        $writer->writeObjectValue('lower', $this->getLower());
        $writer->writeFloatValue('rest', $this->getRest());
        $writer->writeObjectValue('upper', $this->getUpper());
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
     * Sets the controlGroup property value. The figure over the Contacts of the Control group
     * @param float|null $value Value to set for the controlGroup property.
    */
    public function setControlGroup(?float $value): void {
        $this->getBackingStore()->set('controlGroup', $value);
    }

    /**
     * Sets the difference property value. `rest` minus `controlGroup`
     * @param float|null $value Value to set for the difference property.
    */
    public function setDifference(?float $value): void {
        $this->getBackingStore()->set('difference', $value);
    }

    /**
     * Sets the lower property value. The lower end of the difference's 95% confidence interval; null while either group has fewerthan two Contacts
     * @param ControlGroupComparison_lower|null $value Value to set for the lower property.
    */
    public function setLower(?ControlGroupComparison_lower $value): void {
        $this->getBackingStore()->set('lower', $value);
    }

    /**
     * Sets the rest property value. The figure over every other Contact
     * @param float|null $value Value to set for the rest property.
    */
    public function setRest(?float $value): void {
        $this->getBackingStore()->set('rest', $value);
    }

    /**
     * Sets the upper property value. The upper end of the difference's 95% confidence interval; null while either group has fewerthan two Contacts
     * @param ControlGroupComparison_upper|null $value Value to set for the upper property.
    */
    public function setUpper(?ControlGroupComparison_upper $value): void {
        $this->getBackingStore()->set('upper', $value);
    }

}
