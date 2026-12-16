<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

class PathPreviewResult implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new PathPreviewResult and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return PathPreviewResult
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): PathPreviewResult {
        return new PathPreviewResult();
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
            'keyValue' => fn(ParseNode $n) => $o->setKeyValue($n->getStringValue()),
            'nextOccurrence' => fn(ParseNode $n) => $o->setNextOccurrence($n->getDateTimeValue()),
            'steps' => fn(ParseNode $n) => $o->setSteps($n->getCollectionOfObjectValues([PathPreviewStep::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the keyValue property value. The keyValue property
     * @return string|null
    */
    public function getKeyValue(): ?string {
        $val = $this->getBackingStore()->get('keyValue');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'keyValue'");
    }

    /**
     * Gets the nextOccurrence property value. The nextOccurrence property
     * @return DateTime|null
    */
    public function getNextOccurrence(): ?DateTime {
        $val = $this->getBackingStore()->get('nextOccurrence');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'nextOccurrence'");
    }

    /**
     * Gets the steps property value. The steps property
     * @return array<PathPreviewStep>|null
    */
    public function getSteps(): ?array {
        $val = $this->getBackingStore()->get('steps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, PathPreviewStep::class);
            /** @var array<PathPreviewStep>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'steps'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('keyValue', $this->getKeyValue());
        $writer->writeDateTimeValue('nextOccurrence', $this->getNextOccurrence());
        $writer->writeCollectionOfObjectValues('steps', $this->getSteps());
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
     * Sets the keyValue property value. The keyValue property
     * @param string|null $value Value to set for the keyValue property.
    */
    public function setKeyValue(?string $value): void {
        $this->getBackingStore()->set('keyValue', $value);
    }

    /**
     * Sets the nextOccurrence property value. The nextOccurrence property
     * @param DateTime|null $value Value to set for the nextOccurrence property.
    */
    public function setNextOccurrence(?DateTime $value): void {
        $this->getBackingStore()->set('nextOccurrence', $value);
    }

    /**
     * Sets the steps property value. The steps property
     * @param array<PathPreviewStep>|null $value Value to set for the steps property.
    */
    public function setSteps(?array $value): void {
        $this->getBackingStore()->set('steps', $value);
    }

}
