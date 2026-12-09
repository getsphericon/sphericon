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
 * The enrollments that went on at once from one Wait until on a date instead of waiting, by why:read from what each kept when it reached the Step, counted on the moment it left it
*/
class AutomationWaitUntilFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationWaitUntilFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationWaitUntilFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationWaitUntilFigures {
        return new AutomationWaitUntilFigures();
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
     * Gets the beyondBound property value. Its moment lay more than 366 days ahead, such as a yearly date whose value is itself in thefuture
     * @return int|null
    */
    public function getBeyondBound(): ?int {
        $val = $this->getBackingStore()->get('beyondBound');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'beyondBound'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'beyondBound' => fn(ParseNode $n) => $o->setBeyondBound($n->getIntegerValue()),
            'noDate' => fn(ParseNode $n) => $o->setNoDate($n->getIntegerValue()),
            'past' => fn(ParseNode $n) => $o->setPast($n->getIntegerValue()),
            'stepId' => fn(ParseNode $n) => $o->setStepId($n->getStringValue()),
        ];
    }

    /**
     * Gets the noDate property value. The contact held no date in the field, or a value that is no date
     * @return int|null
    */
    public function getNoDate(): ?int {
        $val = $this->getBackingStore()->get('noDate');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'noDate'");
    }

    /**
     * Gets the past property value. Its moment had passed: a once date before the arrival
     * @return int|null
    */
    public function getPast(): ?int {
        $val = $this->getBackingStore()->get('past');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'past'");
    }

    /**
     * Gets the stepId property value. The Wait until's Step id, the same in every version
     * @return string|null
    */
    public function getStepId(): ?string {
        $val = $this->getBackingStore()->get('stepId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'stepId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('beyondBound', $this->getBeyondBound());
        $writer->writeIntegerValue('noDate', $this->getNoDate());
        $writer->writeIntegerValue('past', $this->getPast());
        $writer->writeStringValue('stepId', $this->getStepId());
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
     * Sets the beyondBound property value. Its moment lay more than 366 days ahead, such as a yearly date whose value is itself in thefuture
     * @param int|null $value Value to set for the beyondBound property.
    */
    public function setBeyondBound(?int $value): void {
        $this->getBackingStore()->set('beyondBound', $value);
    }

    /**
     * Sets the noDate property value. The contact held no date in the field, or a value that is no date
     * @param int|null $value Value to set for the noDate property.
    */
    public function setNoDate(?int $value): void {
        $this->getBackingStore()->set('noDate', $value);
    }

    /**
     * Sets the past property value. Its moment had passed: a once date before the arrival
     * @param int|null $value Value to set for the past property.
    */
    public function setPast(?int $value): void {
        $this->getBackingStore()->set('past', $value);
    }

    /**
     * Sets the stepId property value. The Wait until's Step id, the same in every version
     * @param string|null $value Value to set for the stepId property.
    */
    public function setStepId(?string $value): void {
        $this->getBackingStore()->set('stepId', $value);
    }

}
