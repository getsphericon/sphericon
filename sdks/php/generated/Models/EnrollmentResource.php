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

/**
 * One Contact's progress through an Automation. Erased with the Contact.
*/
class EnrollmentResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EnrollmentResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EnrollmentResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EnrollmentResource {
        return new EnrollmentResource();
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
     * Gets the automationId property value. The Automation the Contact was enrolled in
     * @return string|null
    */
    public function getAutomationId(): ?string {
        $val = $this->getBackingStore()->get('automationId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationId'");
    }

    /**
     * Gets the awaited property value. The Events its Wait for event Steps arrived on, by name (ADR 0136): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
     * @return array<KeptEvent>|null
    */
    public function getAwaited(): ?array {
        $val = $this->getBackingStore()->get('awaited');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, KeptEvent::class);
            /** @var array<KeptEvent>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'awaited'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the contactId property value. The enrolled Contact
     * @return string|null
    */
    public function getContactId(): ?string {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
    }

    /**
     * Gets the createdAt property value. When the Contact was enrolled
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the currentStepId property value. Id of the Step of its version the Enrollment stands on (ADR 0122): a wait while it waits, the Step it ended on once it ended; absent only for a version of no Steps
     * @return string|null
    */
    public function getCurrentStepId(): ?string {
        $val = $this->getBackingStore()->get('currentStepId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'currentStepId'");
    }

    /**
     * Gets the decidingAction property value. The Event action that decided the exit or goal, when one did.
     * @return string|null
    */
    public function getDecidingAction(): ?string {
        $val = $this->getBackingStore()->get('decidingAction');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'decidingAction'");
    }

    /**
     * Gets the deferralCause property value. Why the send of the Step the Enrollment stands on waits: the cause of its latest Deferral; absent whenever `deferredSince` is
     * @return DeferralCause|null
    */
    public function getDeferralCause(): ?DeferralCause {
        $val = $this->getBackingStore()->get('deferralCause');
        if (is_null($val) || $val instanceof DeferralCause) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deferralCause'");
    }

    /**
     * Gets the deferredSince property value. Since when the send of the Step the Enrollment stands on waits: the first Deferral at the Step (ADR 0178); absent once it moves on, and while its send is not deferred
     * @return DateTime|null
    */
    public function getDeferredSince(): ?DateTime {
        $val = $this->getBackingStore()->get('deferredSince');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deferredSince'");
    }

    /**
     * Gets the endedAt property value. When the Enrollment completed, failed, exited or reached its goal.
     * @return DateTime|null
    */
    public function getEndedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('endedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'endedAt'");
    }

    /**
     * Gets the exitReason property value. Why an exited Enrollment stopped.
     * @return EnrollmentExitReason|null
    */
    public function getExitReason(): ?EnrollmentExitReason {
        $val = $this->getBackingStore()->get('exitReason');
        if (is_null($val) || $val instanceof EnrollmentExitReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'exitReason'");
    }

    /**
     * Gets the failure property value. Present when the Enrollment failed.
     * @return EnrollmentFailure|null
    */
    public function getFailure(): ?EnrollmentFailure {
        $val = $this->getBackingStore()->get('failure');
        if (is_null($val) || $val instanceof EnrollmentFailure) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'failure'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getStringValue()),
            'awaited' => fn(ParseNode $n) => $o->setAwaited($n->getCollectionOfObjectValues([KeptEvent::class, 'createFromDiscriminatorValue'])),
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getStringValue()),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'currentStepId' => fn(ParseNode $n) => $o->setCurrentStepId($n->getStringValue()),
            'decidingAction' => fn(ParseNode $n) => $o->setDecidingAction($n->getStringValue()),
            'deferralCause' => fn(ParseNode $n) => $o->setDeferralCause($n->getEnumValue(DeferralCause::class)),
            'deferredSince' => fn(ParseNode $n) => $o->setDeferredSince($n->getDateTimeValue()),
            'endedAt' => fn(ParseNode $n) => $o->setEndedAt($n->getDateTimeValue()),
            'exitReason' => fn(ParseNode $n) => $o->setExitReason($n->getEnumValue(EnrollmentExitReason::class)),
            'failure' => fn(ParseNode $n) => $o->setFailure($n->getObjectValue([EnrollmentFailure::class, 'createFromDiscriminatorValue'])),
            'http' => fn(ParseNode $n) => $o->setHttp($n->getCollectionOfObjectValues([KeptResponse::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'keyValue' => fn(ParseNode $n) => $o->setKeyValue($n->getStringValue()),
            'occurrence' => fn(ParseNode $n) => $o->setOccurrence($n->getObjectValue([EnrollmentOccurrence::class, 'createFromDiscriminatorValue'])),
            'ordinal' => fn(ParseNode $n) => $o->setOrdinal($n->getIntegerValue()),
            'progressState' => fn(ParseNode $n) => $o->setProgressState($n->getEnumValue(EnrollmentProgressState::class)),
            'resumeAt' => fn(ParseNode $n) => $o->setResumeAt($n->getDateTimeValue()),
            'segmentEntry' => fn(ParseNode $n) => $o->setSegmentEntry($n->getObjectValue([SegmentEnrollmentEntry::class, 'createFromDiscriminatorValue'])),
            'timeline' => fn(ParseNode $n) => $o->setTimeline($n->getCollectionOfObjectValues([EnrollmentTimelineStep::class, 'createFromDiscriminatorValue'])),
            'updatedAt' => fn(ParseNode $n) => $o->setUpdatedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the http property value. The responses its HTTP steps received, by name (ADR 0161): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
     * @return array<KeptResponse>|null
    */
    public function getHttp(): ?array {
        $val = $this->getBackingStore()->get('http');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, KeptResponse::class);
            /** @var array<KeptResponse>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'http'");
    }

    /**
     * Gets the id property value. Unique identifier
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
     * Gets the keyValue property value. The value of the automation's Enrollment key the triggering Event carried, the property'sstring form (ADR 0165); absent for an automation with no key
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
     * Gets the occurrence property value. The occurrence of the automation's date Trigger the Enrollment was made for (ADR 0126): whichyear's anniversary, or the once date's one occurrence; absent for an Enrollment an Event or arule's enroll action began
     * @return EnrollmentOccurrence|null
    */
    public function getOccurrence(): ?EnrollmentOccurrence {
        $val = $this->getBackingStore()->get('occurrence');
        if (is_null($val) || $val instanceof EnrollmentOccurrence) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'occurrence'");
    }

    /**
     * Gets the ordinal property value. Which of the contact's enrollments in the automation it is: 1 for the first, plus one for eachafter it, an enrollment that ended as it was made included
     * @return int|null
    */
    public function getOrdinal(): ?int {
        $val = $this->getBackingStore()->get('ordinal');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'ordinal'");
    }

    /**
     * Gets the progressState property value. Where the Enrollment is
     * @return EnrollmentProgressState|null
    */
    public function getProgressState(): ?EnrollmentProgressState {
        $val = $this->getBackingStore()->get('progressState');
        if (is_null($val) || $val instanceof EnrollmentProgressState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'progressState'");
    }

    /**
     * Gets the resumeAt property value. When the wait the Enrollment stands on is due: a wait Step's, computed once when it reached the wait (ADR 0124), or, while the send of its Step is deferred, when the send is tried again (ADR 0178)
     * @return DateTime|null
    */
    public function getResumeAt(): ?DateTime {
        $val = $this->getBackingStore()->get('resumeAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'resumeAt'");
    }

    /**
     * Gets the segmentEntry property value. The Segment version and observation that started this Enrollment (ADR 0316).
     * @return SegmentEnrollmentEntry|null
    */
    public function getSegmentEntry(): ?SegmentEnrollmentEntry {
        $val = $this->getBackingStore()->get('segmentEntry');
        if (is_null($val) || $val instanceof SegmentEnrollmentEntry) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'segmentEntry'");
    }

    /**
     * Gets the timeline property value. The Steps the Enrollment reached, in order.
     * @return array<EnrollmentTimelineStep>|null
    */
    public function getTimeline(): ?array {
        $val = $this->getBackingStore()->get('timeline');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, EnrollmentTimelineStep::class);
            /** @var array<EnrollmentTimelineStep>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'timeline'");
    }

    /**
     * Gets the updatedAt property value. Last update timestamp
     * @return DateTime|null
    */
    public function getUpdatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('updatedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updatedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('automationId', $this->getAutomationId());
        $writer->writeCollectionOfObjectValues('awaited', $this->getAwaited());
        $writer->writeStringValue('contactId', $this->getContactId());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeStringValue('currentStepId', $this->getCurrentStepId());
        $writer->writeStringValue('decidingAction', $this->getDecidingAction());
        $writer->writeEnumValue('deferralCause', $this->getDeferralCause());
        $writer->writeDateTimeValue('deferredSince', $this->getDeferredSince());
        $writer->writeDateTimeValue('endedAt', $this->getEndedAt());
        $writer->writeEnumValue('exitReason', $this->getExitReason());
        $writer->writeObjectValue('failure', $this->getFailure());
        $writer->writeCollectionOfObjectValues('http', $this->getHttp());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('keyValue', $this->getKeyValue());
        $writer->writeObjectValue('occurrence', $this->getOccurrence());
        $writer->writeIntegerValue('ordinal', $this->getOrdinal());
        $writer->writeEnumValue('progressState', $this->getProgressState());
        $writer->writeDateTimeValue('resumeAt', $this->getResumeAt());
        $writer->writeObjectValue('segmentEntry', $this->getSegmentEntry());
        $writer->writeCollectionOfObjectValues('timeline', $this->getTimeline());
        $writer->writeDateTimeValue('updatedAt', $this->getUpdatedAt());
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
     * Sets the automationId property value. The Automation the Contact was enrolled in
     * @param string|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?string $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the awaited property value. The Events its Wait for event Steps arrived on, by name (ADR 0136): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
     * @param array<KeptEvent>|null $value Value to set for the awaited property.
    */
    public function setAwaited(?array $value): void {
        $this->getBackingStore()->set('awaited', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the contactId property value. The enrolled Contact
     * @param string|null $value Value to set for the contactId property.
    */
    public function setContactId(?string $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the createdAt property value. When the Contact was enrolled
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the currentStepId property value. Id of the Step of its version the Enrollment stands on (ADR 0122): a wait while it waits, the Step it ended on once it ended; absent only for a version of no Steps
     * @param string|null $value Value to set for the currentStepId property.
    */
    public function setCurrentStepId(?string $value): void {
        $this->getBackingStore()->set('currentStepId', $value);
    }

    /**
     * Sets the decidingAction property value. The Event action that decided the exit or goal, when one did.
     * @param string|null $value Value to set for the decidingAction property.
    */
    public function setDecidingAction(?string $value): void {
        $this->getBackingStore()->set('decidingAction', $value);
    }

    /**
     * Sets the deferralCause property value. Why the send of the Step the Enrollment stands on waits: the cause of its latest Deferral; absent whenever `deferredSince` is
     * @param DeferralCause|null $value Value to set for the deferralCause property.
    */
    public function setDeferralCause(?DeferralCause $value): void {
        $this->getBackingStore()->set('deferralCause', $value);
    }

    /**
     * Sets the deferredSince property value. Since when the send of the Step the Enrollment stands on waits: the first Deferral at the Step (ADR 0178); absent once it moves on, and while its send is not deferred
     * @param DateTime|null $value Value to set for the deferredSince property.
    */
    public function setDeferredSince(?DateTime $value): void {
        $this->getBackingStore()->set('deferredSince', $value);
    }

    /**
     * Sets the endedAt property value. When the Enrollment completed, failed, exited or reached its goal.
     * @param DateTime|null $value Value to set for the endedAt property.
    */
    public function setEndedAt(?DateTime $value): void {
        $this->getBackingStore()->set('endedAt', $value);
    }

    /**
     * Sets the exitReason property value. Why an exited Enrollment stopped.
     * @param EnrollmentExitReason|null $value Value to set for the exitReason property.
    */
    public function setExitReason(?EnrollmentExitReason $value): void {
        $this->getBackingStore()->set('exitReason', $value);
    }

    /**
     * Sets the failure property value. Present when the Enrollment failed.
     * @param EnrollmentFailure|null $value Value to set for the failure property.
    */
    public function setFailure(?EnrollmentFailure $value): void {
        $this->getBackingStore()->set('failure', $value);
    }

    /**
     * Sets the http property value. The responses its HTTP steps received, by name (ADR 0161): kept while the Enrollment runs, and cleared when it ends, so empty once it ended
     * @param array<KeptResponse>|null $value Value to set for the http property.
    */
    public function setHttp(?array $value): void {
        $this->getBackingStore()->set('http', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the keyValue property value. The value of the automation's Enrollment key the triggering Event carried, the property'sstring form (ADR 0165); absent for an automation with no key
     * @param string|null $value Value to set for the keyValue property.
    */
    public function setKeyValue(?string $value): void {
        $this->getBackingStore()->set('keyValue', $value);
    }

    /**
     * Sets the occurrence property value. The occurrence of the automation's date Trigger the Enrollment was made for (ADR 0126): whichyear's anniversary, or the once date's one occurrence; absent for an Enrollment an Event or arule's enroll action began
     * @param EnrollmentOccurrence|null $value Value to set for the occurrence property.
    */
    public function setOccurrence(?EnrollmentOccurrence $value): void {
        $this->getBackingStore()->set('occurrence', $value);
    }

    /**
     * Sets the ordinal property value. Which of the contact's enrollments in the automation it is: 1 for the first, plus one for eachafter it, an enrollment that ended as it was made included
     * @param int|null $value Value to set for the ordinal property.
    */
    public function setOrdinal(?int $value): void {
        $this->getBackingStore()->set('ordinal', $value);
    }

    /**
     * Sets the progressState property value. Where the Enrollment is
     * @param EnrollmentProgressState|null $value Value to set for the progressState property.
    */
    public function setProgressState(?EnrollmentProgressState $value): void {
        $this->getBackingStore()->set('progressState', $value);
    }

    /**
     * Sets the resumeAt property value. When the wait the Enrollment stands on is due: a wait Step's, computed once when it reached the wait (ADR 0124), or, while the send of its Step is deferred, when the send is tried again (ADR 0178)
     * @param DateTime|null $value Value to set for the resumeAt property.
    */
    public function setResumeAt(?DateTime $value): void {
        $this->getBackingStore()->set('resumeAt', $value);
    }

    /**
     * Sets the segmentEntry property value. The Segment version and observation that started this Enrollment (ADR 0316).
     * @param SegmentEnrollmentEntry|null $value Value to set for the segmentEntry property.
    */
    public function setSegmentEntry(?SegmentEnrollmentEntry $value): void {
        $this->getBackingStore()->set('segmentEntry', $value);
    }

    /**
     * Sets the timeline property value. The Steps the Enrollment reached, in order.
     * @param array<EnrollmentTimelineStep>|null $value Value to set for the timeline property.
    */
    public function setTimeline(?array $value): void {
        $this->getBackingStore()->set('timeline', $value);
    }

    /**
     * Sets the updatedAt property value. Last update timestamp
     * @param DateTime|null $value Value to set for the updatedAt property.
    */
    public function setUpdatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('updatedAt', $value);
    }

}
