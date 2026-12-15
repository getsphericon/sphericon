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
 * How many times a Set field step was skipped, by reason
*/
class AutomationSetFieldSkippedCounts implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationSetFieldSkippedCounts and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationSetFieldSkippedCounts
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationSetFieldSkippedCounts {
        return new AutomationSetFieldSkippedCounts();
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
            'noField' => fn(ParseNode $n) => $o->setNoField($n->getIntegerValue()),
            'noProperty' => fn(ParseNode $n) => $o->setNoProperty($n->getIntegerValue()),
            'typeMismatch' => fn(ParseNode $n) => $o->setTypeMismatch($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the noField property value. The field is gone from the catalogue, or its type changed since the version was published
     * @return int|null
    */
    public function getNoField(): ?int {
        $val = $this->getBackingStore()->get('noField');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'noField'");
    }

    /**
     * Gets the noProperty property value. The `event` the Enrollment began with lacked the property
     * @return int|null
    */
    public function getNoProperty(): ?int {
        $val = $this->getBackingStore()->get('noProperty');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'noProperty'");
    }

    /**
     * Gets the typeMismatch property value. The field's type does not read the value copied
     * @return int|null
    */
    public function getTypeMismatch(): ?int {
        $val = $this->getBackingStore()->get('typeMismatch');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'typeMismatch'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('noField', $this->getNoField());
        $writer->writeIntegerValue('noProperty', $this->getNoProperty());
        $writer->writeIntegerValue('typeMismatch', $this->getTypeMismatch());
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
     * Sets the noField property value. The field is gone from the catalogue, or its type changed since the version was published
     * @param int|null $value Value to set for the noField property.
    */
    public function setNoField(?int $value): void {
        $this->getBackingStore()->set('noField', $value);
    }

    /**
     * Sets the noProperty property value. The `event` the Enrollment began with lacked the property
     * @param int|null $value Value to set for the noProperty property.
    */
    public function setNoProperty(?int $value): void {
        $this->getBackingStore()->set('noProperty', $value);
    }

    /**
     * Sets the typeMismatch property value. The field's type does not read the value copied
     * @param int|null $value Value to set for the typeMismatch property.
    */
    public function setTypeMismatch(?int $value): void {
        $this->getBackingStore()->set('typeMismatch', $value);
    }

}
