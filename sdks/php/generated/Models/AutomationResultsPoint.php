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
 * One step of an automation's results: a Report day, or in a period longer than 92 days a week fromMonday, of which the first and the last may be cut by the period
*/
class AutomationResultsPoint implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationResultsPoint and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationResultsPoint
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationResultsPoint {
        return new AutomationResultsPoint();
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
     * Gets the completed property value. Enrollments that walked every step and ended in it
     * @return int|null
    */
    public function getCompleted(): ?int {
        $val = $this->getBackingStore()->get('completed');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'completed'");
    }

    /**
     * Gets the entered property value. Enrollments that began: their triggering Event occurred in it
     * @return int|null
    */
    public function getEntered(): ?int {
        $val = $this->getBackingStore()->get('entered');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'entered'");
    }

    /**
     * Gets the exited property value. Enrollments that left early in it, for example after a matching exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
     * @return int|null
    */
    public function getExited(): ?int {
        $val = $this->getBackingStore()->get('exited');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'exited'");
    }

    /**
     * Gets the failed property value. Enrollments that ended in it on a step that failed
     * @return int|null
    */
    public function getFailed(): ?int {
        $val = $this->getBackingStore()->get('failed');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'failed'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'completed' => fn(ParseNode $n) => $o->setCompleted($n->getIntegerValue()),
            'entered' => fn(ParseNode $n) => $o->setEntered($n->getIntegerValue()),
            'exited' => fn(ParseNode $n) => $o->setExited($n->getIntegerValue()),
            'failed' => fn(ParseNode $n) => $o->setFailed($n->getIntegerValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'goalReached' => fn(ParseNode $n) => $o->setGoalReached($n->getIntegerValue()),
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
     * Gets the goalReached property value. Enrollments that ended in it because their goal event was recorded
     * @return int|null
    */
    public function getGoalReached(): ?int {
        $val = $this->getBackingStore()->get('goalReached');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'goalReached'");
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
        $writer->writeIntegerValue('completed', $this->getCompleted());
        $writer->writeIntegerValue('entered', $this->getEntered());
        $writer->writeIntegerValue('exited', $this->getExited());
        $writer->writeIntegerValue('failed', $this->getFailed());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeIntegerValue('goalReached', $this->getGoalReached());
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
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the completed property value. Enrollments that walked every step and ended in it
     * @param int|null $value Value to set for the completed property.
    */
    public function setCompleted(?int $value): void {
        $this->getBackingStore()->set('completed', $value);
    }

    /**
     * Sets the entered property value. Enrollments that began: their triggering Event occurred in it
     * @param int|null $value Value to set for the entered property.
    */
    public function setEntered(?int $value): void {
        $this->getBackingStore()->set('entered', $value);
    }

    /**
     * Sets the exited property value. Enrollments that left early in it, for example after a matching exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
     * @param int|null $value Value to set for the exited property.
    */
    public function setExited(?int $value): void {
        $this->getBackingStore()->set('exited', $value);
    }

    /**
     * Sets the failed property value. Enrollments that ended in it on a step that failed
     * @param int|null $value Value to set for the failed property.
    */
    public function setFailed(?int $value): void {
        $this->getBackingStore()->set('failed', $value);
    }

    /**
     * Sets the from property value. The first Report day, `YYYY-MM-DD`
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the goalReached property value. Enrollments that ended in it because their goal event was recorded
     * @param int|null $value Value to set for the goalReached property.
    */
    public function setGoalReached(?int $value): void {
        $this->getBackingStore()->set('goalReached', $value);
    }

    /**
     * Sets the to property value. The last Report day, included
     * @param string|null $value Value to set for the to property.
    */
    public function setTo(?string $value): void {
        $this->getBackingStore()->set('to', $value);
    }

}
