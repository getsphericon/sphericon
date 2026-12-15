<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * A Step that sends each Enrollment down one of its paths by weight (ADR 0124): a hash of theContact, the Split and the Enrollment's ordinal chooses the path, so the same Enrollment alwaystakes the same path and a new Enrollment of the Contact draws again. In an Automation with ayearly date Trigger the anniversary year takes the ordinal's place, so the Contact draws againeach year (ADR 0126). An empty path is a holdout. The paths rejoin at the Step after the Split.
*/
class SplitStep implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SplitStep and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SplitStep
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SplitStep {
        return new SplitStep();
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
     * Gets the conversionWindowDays property value. How long after an Enrollment passes the Split its goal still counts for the Split's path, indays (ADR 0192)
     * @return int|null
    */
    public function getConversionWindowDays(): ?int {
        $val = $this->getBackingStore()->get('conversionWindowDays');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'conversionWindowDays'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'conversionWindowDays' => fn(ParseNode $n) => $o->setConversionWindowDays($n->getIntegerValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'paths' => fn(ParseNode $n) => $o->setPaths($n->getCollectionOfObjectValues([SplitPath::class, 'createFromDiscriminatorValue'])),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(SplitStep_type::class)),
        ];
    }

    /**
     * Gets the id property value. The Step's id
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the paths property value. The paths, in order. The first is the control every other path is compared with.
     * @return array<SplitPath>|null
    */
    public function getPaths(): ?array {
        $val = $this->getBackingStore()->get('paths');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, SplitPath::class);
            /** @var array<SplitPath>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'paths'");
    }

    /**
     * Gets the type property value. The type property
     * @return SplitStep_type|null
    */
    public function getType(): ?SplitStep_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof SplitStep_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('conversionWindowDays', $this->getConversionWindowDays());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeCollectionOfObjectValues('paths', $this->getPaths());
        $writer->writeEnumValue('type', $this->getType());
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
     * Sets the conversionWindowDays property value. How long after an Enrollment passes the Split its goal still counts for the Split's path, indays (ADR 0192)
     * @param int|null $value Value to set for the conversionWindowDays property.
    */
    public function setConversionWindowDays(?int $value): void {
        $this->getBackingStore()->set('conversionWindowDays', $value);
    }

    /**
     * Sets the id property value. The Step's id
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the paths property value. The paths, in order. The first is the control every other path is compared with.
     * @param array<SplitPath>|null $value Value to set for the paths property.
    */
    public function setPaths(?array $value): void {
        $this->getBackingStore()->set('paths', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param SplitStep_type|null $value Value to set for the type property.
    */
    public function setType(?SplitStep_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}
