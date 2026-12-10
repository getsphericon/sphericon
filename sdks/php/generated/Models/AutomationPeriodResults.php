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
 * One period of an automation's results. Each count is what happened in the period: anenrollment counts as entered on the Report day it began and under its outcome on the Report dayit ended, whenever it began, so an enrollment still running counts as entered only.
*/
class AutomationPeriodResults implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationPeriodResults and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationPeriodResults
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationPeriodResults {
        return new AutomationPeriodResults();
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
     * Gets the averageDurationSeconds property value. Mean time in whole seconds from the beginning to the end of the enrollments that ended inthe period, whatever their outcome; null when none ended
     * @return AutomationPeriodResults_averageDurationSeconds|null
    */
    public function getAverageDurationSeconds(): ?AutomationPeriodResults_averageDurationSeconds {
        $val = $this->getBackingStore()->get('averageDurationSeconds');
        if (is_null($val) || $val instanceof AutomationPeriodResults_averageDurationSeconds) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'averageDurationSeconds'");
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
     * Gets the contacts property value. Distinct contacts among the enrollments that began in the period: fewer than `entered` when acontact entered more than once
     * @return int|null
    */
    public function getContacts(): ?int {
        $val = $this->getBackingStore()->get('contacts');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contacts'");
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
     * Gets the exited property value. Enrollments that left early in it: an unsubscribe from the automation or an exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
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
            'averageDurationSeconds' => fn(ParseNode $n) => $o->setAverageDurationSeconds($n->getObjectValue([AutomationPeriodResults_averageDurationSeconds::class, 'createFromDiscriminatorValue'])),
            'completed' => fn(ParseNode $n) => $o->setCompleted($n->getIntegerValue()),
            'contacts' => fn(ParseNode $n) => $o->setContacts($n->getIntegerValue()),
            'entered' => fn(ParseNode $n) => $o->setEntered($n->getIntegerValue()),
            'exited' => fn(ParseNode $n) => $o->setExited($n->getIntegerValue()),
            'failed' => fn(ParseNode $n) => $o->setFailed($n->getIntegerValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'goalReached' => fn(ParseNode $n) => $o->setGoalReached($n->getIntegerValue()),
            'revenue' => fn(ParseNode $n) => $o->setRevenue($n->getObjectValue([MessageRevenue::class, 'createFromDiscriminatorValue'])),
            'revenuePerRecipient' => fn(ParseNode $n) => $o->setRevenuePerRecipient($n->getObjectValue([RevenuePerRecipient::class, 'createFromDiscriminatorValue'])),
            'skipped' => fn(ParseNode $n) => $o->setSkipped($n->getObjectValue([AutomationSkippedCounts::class, 'createFromDiscriminatorValue'])),
            'to' => fn(ParseNode $n) => $o->setTo($n->getStringValue()),
        ];
    }

    /**
     * Gets the from property value. The period's first Report day, `YYYY-MM-DD` in the Workspace time zone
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
     * Gets the revenue property value. The orders credited to the automation that were completed in the period, and the net changeof its revenue in the period: every Movement of a credited Order counts on its own day (ADR 0064)
     * @return MessageRevenue|null
    */
    public function getRevenue(): ?MessageRevenue {
        $val = $this->getBackingStore()->get('revenue');
        if (is_null($val) || $val instanceof MessageRevenue) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revenue'");
    }

    /**
     * Gets the revenuePerRecipient property value. The period's send cohort (ADR 0191): the revenue credited to clicks of the automation'smessages sent in the period, whenever its Movements are dated, refunds included, over thetracked messages sent in it; untracked messages excluded, not revenue per Contact. It differsfrom `revenue`, which is dated by Movements.
     * @return RevenuePerRecipient|null
    */
    public function getRevenuePerRecipient(): ?RevenuePerRecipient {
        $val = $this->getBackingStore()->get('revenuePerRecipient');
        if (is_null($val) || $val instanceof RevenuePerRecipient) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'revenuePerRecipient'");
    }

    /**
     * Gets the skipped property value. Entries the entry checks refused in the period, by reason (ADR 0127), each on the Report day ofthe moment it would have begun
     * @return AutomationSkippedCounts|null
    */
    public function getSkipped(): ?AutomationSkippedCounts {
        $val = $this->getBackingStore()->get('skipped');
        if (is_null($val) || $val instanceof AutomationSkippedCounts) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skipped'");
    }

    /**
     * Gets the to property value. The period's last Report day, included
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
        $writer->writeObjectValue('averageDurationSeconds', $this->getAverageDurationSeconds());
        $writer->writeIntegerValue('completed', $this->getCompleted());
        $writer->writeIntegerValue('contacts', $this->getContacts());
        $writer->writeIntegerValue('entered', $this->getEntered());
        $writer->writeIntegerValue('exited', $this->getExited());
        $writer->writeIntegerValue('failed', $this->getFailed());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeIntegerValue('goalReached', $this->getGoalReached());
        $writer->writeObjectValue('revenue', $this->getRevenue());
        $writer->writeObjectValue('revenuePerRecipient', $this->getRevenuePerRecipient());
        $writer->writeObjectValue('skipped', $this->getSkipped());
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
     * Sets the averageDurationSeconds property value. Mean time in whole seconds from the beginning to the end of the enrollments that ended inthe period, whatever their outcome; null when none ended
     * @param AutomationPeriodResults_averageDurationSeconds|null $value Value to set for the averageDurationSeconds property.
    */
    public function setAverageDurationSeconds(?AutomationPeriodResults_averageDurationSeconds $value): void {
        $this->getBackingStore()->set('averageDurationSeconds', $value);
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
     * Sets the contacts property value. Distinct contacts among the enrollments that began in the period: fewer than `entered` when acontact entered more than once
     * @param int|null $value Value to set for the contacts property.
    */
    public function setContacts(?int $value): void {
        $this->getBackingStore()->set('contacts', $value);
    }

    /**
     * Sets the entered property value. Enrollments that began: their triggering Event occurred in it
     * @param int|null $value Value to set for the entered property.
    */
    public function setEntered(?int $value): void {
        $this->getBackingStore()->set('entered', $value);
    }

    /**
     * Sets the exited property value. Enrollments that left early in it: an unsubscribe from the automation or an exit event. Askipped send (no address, an opt-out from the Channel, a suppression) moves on instead.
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
     * Sets the from property value. The period's first Report day, `YYYY-MM-DD` in the Workspace time zone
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
     * Sets the revenue property value. The orders credited to the automation that were completed in the period, and the net changeof its revenue in the period: every Movement of a credited Order counts on its own day (ADR 0064)
     * @param MessageRevenue|null $value Value to set for the revenue property.
    */
    public function setRevenue(?MessageRevenue $value): void {
        $this->getBackingStore()->set('revenue', $value);
    }

    /**
     * Sets the revenuePerRecipient property value. The period's send cohort (ADR 0191): the revenue credited to clicks of the automation'smessages sent in the period, whenever its Movements are dated, refunds included, over thetracked messages sent in it; untracked messages excluded, not revenue per Contact. It differsfrom `revenue`, which is dated by Movements.
     * @param RevenuePerRecipient|null $value Value to set for the revenuePerRecipient property.
    */
    public function setRevenuePerRecipient(?RevenuePerRecipient $value): void {
        $this->getBackingStore()->set('revenuePerRecipient', $value);
    }

    /**
     * Sets the skipped property value. Entries the entry checks refused in the period, by reason (ADR 0127), each on the Report day ofthe moment it would have begun
     * @param AutomationSkippedCounts|null $value Value to set for the skipped property.
    */
    public function setSkipped(?AutomationSkippedCounts $value): void {
        $this->getBackingStore()->set('skipped', $value);
    }

    /**
     * Sets the to property value. The period's last Report day, included
     * @param string|null $value Value to set for the to property.
    */
    public function setTo(?string $value): void {
        $this->getBackingStore()->set('to', $value);
    }

}
