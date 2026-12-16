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
 * An automation's engagement figures over its whole history and its results over a period
*/
class AutomationReport implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationReport and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationReport
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationReport {
        return new AutomationReport();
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
     * Gets the bounced property value. Messages the provider reported bounced, read from the delivery result stamped on each message
     * @return int|null
    */
    public function getBounced(): ?int {
        $val = $this->getBackingStore()->get('bounced');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bounced'");
    }

    /**
     * Gets the captured property value. Messages that went through a Test inbox: captured, not delivered; they count as delivered too
     * @return int|null
    */
    public function getCaptured(): ?int {
        $val = $this->getBackingStore()->get('captured');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'captured'");
    }

    /**
     * Gets the clicks property value. Clicks recorded on the automation's emails, every click counted
     * @return int|null
    */
    public function getClicks(): ?int {
        $val = $this->getBackingStore()->get('clicks');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clicks'");
    }

    /**
     * Gets the complained property value. Messages a recipient complained about, read from the delivery result stamped on each message
     * @return int|null
    */
    public function getComplained(): ?int {
        $val = $this->getBackingStore()->get('complained');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complained'");
    }

    /**
     * Gets the delivered property value. Messages the provider reported delivered, read from the delivery result stamped on each message
     * @return int|null
    */
    public function getDelivered(): ?int {
        $val = $this->getBackingStore()->get('delivered');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'delivered'");
    }

    /**
     * Gets the enrollSteps property value. Each Enroll step by its Step id, summed over every version that had it: the Enrollments itmade and the entries it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Enroll step anyEnrollment left in the period.
     * @return array<AutomationEnrollFigures>|null
    */
    public function getEnrollSteps(): ?array {
        $val = $this->getBackingStore()->get('enrollSteps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationEnrollFigures::class);
            /** @var array<AutomationEnrollFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enrollSteps'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'bounced' => fn(ParseNode $n) => $o->setBounced($n->getIntegerValue()),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getIntegerValue()),
            'clicks' => fn(ParseNode $n) => $o->setClicks($n->getIntegerValue()),
            'complained' => fn(ParseNode $n) => $o->setComplained($n->getIntegerValue()),
            'delivered' => fn(ParseNode $n) => $o->setDelivered($n->getIntegerValue()),
            'enrollSteps' => fn(ParseNode $n) => $o->setEnrollSteps($n->getCollectionOfObjectValues([AutomationEnrollFigures::class, 'createFromDiscriminatorValue'])),
            'links' => fn(ParseNode $n) => $o->setLinks($n->getCollectionOfObjectValues([LinkClicks::class, 'createFromDiscriminatorValue'])),
            'machineOpens' => fn(ParseNode $n) => $o->setMachineOpens($n->getObjectValue([OpenCount::class, 'createFromDiscriminatorValue'])),
            'notifySteps' => fn(ParseNode $n) => $o->setNotifySteps($n->getCollectionOfObjectValues([AutomationNotifyFigures::class, 'createFromDiscriminatorValue'])),
            'opens' => fn(ParseNode $n) => $o->setOpens($n->getObjectValue([OpenCount::class, 'createFromDiscriminatorValue'])),
            'optOutSteps' => fn(ParseNode $n) => $o->setOptOutSteps($n->getCollectionOfObjectValues([AutomationOptOutFigures::class, 'createFromDiscriminatorValue'])),
            'paths' => fn(ParseNode $n) => $o->setPaths($n->getCollectionOfObjectValues([AutomationPathFigures::class, 'createFromDiscriminatorValue'])),
            'results' => fn(ParseNode $n) => $o->setResults($n->getObjectValue([AutomationResults::class, 'createFromDiscriminatorValue'])),
            'revenue' => fn(ParseNode $n) => $o->setRevenue($n->getObjectValue([MessageRevenue::class, 'createFromDiscriminatorValue'])),
            'revenuePerRecipient' => fn(ParseNode $n) => $o->setRevenuePerRecipient($n->getObjectValue([RevenuePerRecipient::class, 'createFromDiscriminatorValue'])),
            'setFieldSteps' => fn(ParseNode $n) => $o->setSetFieldSteps($n->getCollectionOfObjectValues([AutomationSetFieldFigures::class, 'createFromDiscriminatorValue'])),
            'splits' => fn(ParseNode $n) => $o->setSplits($n->getCollectionOfObjectValues([AutomationSplitFigures::class, 'createFromDiscriminatorValue'])),
            'steps' => fn(ParseNode $n) => $o->setSteps($n->getCollectionOfObjectValues([AutomationStepFigures::class, 'createFromDiscriminatorValue'])),
            'unsubscribed' => fn(ParseNode $n) => $o->setUnsubscribed($n->getObjectValue([AutomationUnsubscribed::class, 'createFromDiscriminatorValue'])),
            'versionSteps' => fn(ParseNode $n) => $o->setVersionSteps($n->getCollectionOfObjectValues([AutomationVersionStepFigures::class, 'createFromDiscriminatorValue'])),
            'waitUntilSteps' => fn(ParseNode $n) => $o->setWaitUntilSteps($n->getCollectionOfObjectValues([AutomationWaitUntilFigures::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the links property value. One entry per clicked link, most clicked first
     * @return array<LinkClicks>|null
    */
    public function getLinks(): ?array {
        $val = $this->getBackingStore()->get('links');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, LinkClicks::class);
            /** @var array<LinkClicks>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'links'");
    }

    /**
     * Gets the machineOpens property value. Machine opens recorded on the automation's emails, every open counted
     * @return OpenCount|null
    */
    public function getMachineOpens(): ?OpenCount {
        $val = $this->getBackingStore()->get('machineOpens');
        if (is_null($val) || $val instanceof OpenCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'machineOpens'");
    }

    /**
     * Gets the notifySteps property value. Each Notify step by its Step id, summed over every version that had it: the Enrollments whoseNotice it queued and those it skipped, by reason, counted in the current period on the momentthe Enrollment left the Step (ADR 0125). In Step id order: one entry per Notify step anyEnrollment left in the period.
     * @return array<AutomationNotifyFigures>|null
    */
    public function getNotifySteps(): ?array {
        $val = $this->getBackingStore()->get('notifySteps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationNotifyFigures::class);
            /** @var array<AutomationNotifyFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'notifySteps'");
    }

    /**
     * Gets the opens property value. Human opens recorded on the automation's emails, every open counted
     * @return OpenCount|null
    */
    public function getOpens(): ?OpenCount {
        $val = $this->getBackingStore()->get('opens');
        if (is_null($val) || $val instanceof OpenCount) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'opens'");
    }

    /**
     * Gets the optOutSteps property value. Each Record opt-out step by its Step id, summed over every version that had it: the Enrollmentswhose Contact it opted out, or found opted out already, and those it skipped, by reason,counted in the current period on the moment the Enrollment left the Step (ADR 0277). In Step idorder: one entry per Record opt-out step any Enrollment left in the period.
     * @return array<AutomationOptOutFigures>|null
    */
    public function getOptOutSteps(): ?array {
        $val = $this->getBackingStore()->get('optOutSteps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationOptOutFigures::class);
            /** @var array<AutomationOptOutFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'optOutSteps'");
    }

    /**
     * Gets the paths property value. Each path of a Branch (its unknown path included), of a Split and of a Wait for event by itsfork's Step id and its own id: the enrollments that took it and how many of them reached thegoal, over the automation's whole history, each summed over every version that had the path.Sorted by the newest of those versions, then by the fork's place there and the path's place inthe fork: one entry per path an enrollment took, so a path none took has none
     * @return array<AutomationPathFigures>|null
    */
    public function getPaths(): ?array {
        $val = $this->getBackingStore()->get('paths');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationPathFigures::class);
            /** @var array<AutomationPathFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'paths'");
    }

    /**
     * Gets the results property value. What the automation's enrollments did over the chosen period and the period before it
     * @return AutomationResults|null
    */
    public function getResults(): ?AutomationResults {
        $val = $this->getBackingStore()->get('results');
        if (is_null($val) || $val instanceof AutomationResults) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'results'");
    }

    /**
     * Gets the revenue property value. Orders credited to the automation and their net revenue, over its whole history (ADR 0064)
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
     * Gets the revenuePerRecipient property value. The automation's attributed revenue over its tracked messages on every channel, over its whole history (ADR 0191); untracked messages excluded, not revenue per Contact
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
     * Gets the setFieldSteps property value. Each Set field step by its Step id, summed over every version that had it: the Enrollments itwrote for and those it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Set field step anyEnrollment left in the period.
     * @return array<AutomationSetFieldFigures>|null
    */
    public function getSetFieldSteps(): ?array {
        $val = $this->getBackingStore()->get('setFieldSteps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationSetFieldFigures::class);
            /** @var array<AutomationSetFieldFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'setFieldSteps'");
    }

    /**
     * Gets the splits property value. Each Split of the version read (the `version` query, the live one by default): its paths'figures over that version's enrollments and each path other than the first, the control,against the control (ADR 0192). Publishing a new version starts the comparison again, so anearlier version is read by its number. Empty for a version with no Split
     * @return array<AutomationSplitFigures>|null
    */
    public function getSplits(): ?array {
        $val = $this->getBackingStore()->get('splits');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationSplitFigures::class);
            /** @var array<AutomationSplitFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'splits'");
    }

    /**
     * Gets the steps property value. The send Steps' messages by Step id, each summed over every version that had the Step andsorted by the newest of those versions, then by its place there: one entry per Step any of theautomation's messages was sent from or an active enrollment's send waits at now
     * @return array<AutomationStepFigures>|null
    */
    public function getSteps(): ?array {
        $val = $this->getBackingStore()->get('steps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationStepFigures::class);
            /** @var array<AutomationStepFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'steps'");
    }

    /**
     * Gets the unsubscribed property value. The unsubscribes recorded through the automation on each Channel, over its whole history: its`<channel>.unsubscribed` Events. An Erasure clears the automation from an erased Contact'sEvents, so their unsubscribes no longer count here
     * @return AutomationUnsubscribed|null
    */
    public function getUnsubscribed(): ?AutomationUnsubscribed {
        $val = $this->getBackingStore()->get('unsubscribed');
        if (is_null($val) || $val instanceof AutomationUnsubscribed) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsubscribed'");
    }

    /**
     * Gets the versionSteps property value. The send Steps' messages by version and Step id, in version order and, within a version, inits Step order
     * @return array<AutomationVersionStepFigures>|null
    */
    public function getVersionSteps(): ?array {
        $val = $this->getBackingStore()->get('versionSteps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationVersionStepFigures::class);
            /** @var array<AutomationVersionStepFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'versionSteps'");
    }

    /**
     * Gets the waitUntilSteps property value. Each Wait until by its Step id, summed over every version that had it: the enrollments thatleft it in the current period without waiting, because its date had no moment ahead within 366days (ADR 0126). In Step id order: one entry per Wait until any enrollment left so, so one thatevery enrollment waited on has none
     * @return array<AutomationWaitUntilFigures>|null
    */
    public function getWaitUntilSteps(): ?array {
        $val = $this->getBackingStore()->get('waitUntilSteps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, AutomationWaitUntilFigures::class);
            /** @var array<AutomationWaitUntilFigures>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitUntilSteps'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('bounced', $this->getBounced());
        $writer->writeIntegerValue('captured', $this->getCaptured());
        $writer->writeIntegerValue('clicks', $this->getClicks());
        $writer->writeIntegerValue('complained', $this->getComplained());
        $writer->writeIntegerValue('delivered', $this->getDelivered());
        $writer->writeCollectionOfObjectValues('enrollSteps', $this->getEnrollSteps());
        $writer->writeCollectionOfObjectValues('links', $this->getLinks());
        $writer->writeObjectValue('machineOpens', $this->getMachineOpens());
        $writer->writeCollectionOfObjectValues('notifySteps', $this->getNotifySteps());
        $writer->writeObjectValue('opens', $this->getOpens());
        $writer->writeCollectionOfObjectValues('optOutSteps', $this->getOptOutSteps());
        $writer->writeCollectionOfObjectValues('paths', $this->getPaths());
        $writer->writeObjectValue('results', $this->getResults());
        $writer->writeObjectValue('revenue', $this->getRevenue());
        $writer->writeObjectValue('revenuePerRecipient', $this->getRevenuePerRecipient());
        $writer->writeCollectionOfObjectValues('setFieldSteps', $this->getSetFieldSteps());
        $writer->writeCollectionOfObjectValues('splits', $this->getSplits());
        $writer->writeCollectionOfObjectValues('steps', $this->getSteps());
        $writer->writeObjectValue('unsubscribed', $this->getUnsubscribed());
        $writer->writeCollectionOfObjectValues('versionSteps', $this->getVersionSteps());
        $writer->writeCollectionOfObjectValues('waitUntilSteps', $this->getWaitUntilSteps());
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
     * Sets the bounced property value. Messages the provider reported bounced, read from the delivery result stamped on each message
     * @param int|null $value Value to set for the bounced property.
    */
    public function setBounced(?int $value): void {
        $this->getBackingStore()->set('bounced', $value);
    }

    /**
     * Sets the captured property value. Messages that went through a Test inbox: captured, not delivered; they count as delivered too
     * @param int|null $value Value to set for the captured property.
    */
    public function setCaptured(?int $value): void {
        $this->getBackingStore()->set('captured', $value);
    }

    /**
     * Sets the clicks property value. Clicks recorded on the automation's emails, every click counted
     * @param int|null $value Value to set for the clicks property.
    */
    public function setClicks(?int $value): void {
        $this->getBackingStore()->set('clicks', $value);
    }

    /**
     * Sets the complained property value. Messages a recipient complained about, read from the delivery result stamped on each message
     * @param int|null $value Value to set for the complained property.
    */
    public function setComplained(?int $value): void {
        $this->getBackingStore()->set('complained', $value);
    }

    /**
     * Sets the delivered property value. Messages the provider reported delivered, read from the delivery result stamped on each message
     * @param int|null $value Value to set for the delivered property.
    */
    public function setDelivered(?int $value): void {
        $this->getBackingStore()->set('delivered', $value);
    }

    /**
     * Sets the enrollSteps property value. Each Enroll step by its Step id, summed over every version that had it: the Enrollments itmade and the entries it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Enroll step anyEnrollment left in the period.
     * @param array<AutomationEnrollFigures>|null $value Value to set for the enrollSteps property.
    */
    public function setEnrollSteps(?array $value): void {
        $this->getBackingStore()->set('enrollSteps', $value);
    }

    /**
     * Sets the links property value. One entry per clicked link, most clicked first
     * @param array<LinkClicks>|null $value Value to set for the links property.
    */
    public function setLinks(?array $value): void {
        $this->getBackingStore()->set('links', $value);
    }

    /**
     * Sets the machineOpens property value. Machine opens recorded on the automation's emails, every open counted
     * @param OpenCount|null $value Value to set for the machineOpens property.
    */
    public function setMachineOpens(?OpenCount $value): void {
        $this->getBackingStore()->set('machineOpens', $value);
    }

    /**
     * Sets the notifySteps property value. Each Notify step by its Step id, summed over every version that had it: the Enrollments whoseNotice it queued and those it skipped, by reason, counted in the current period on the momentthe Enrollment left the Step (ADR 0125). In Step id order: one entry per Notify step anyEnrollment left in the period.
     * @param array<AutomationNotifyFigures>|null $value Value to set for the notifySteps property.
    */
    public function setNotifySteps(?array $value): void {
        $this->getBackingStore()->set('notifySteps', $value);
    }

    /**
     * Sets the opens property value. Human opens recorded on the automation's emails, every open counted
     * @param OpenCount|null $value Value to set for the opens property.
    */
    public function setOpens(?OpenCount $value): void {
        $this->getBackingStore()->set('opens', $value);
    }

    /**
     * Sets the optOutSteps property value. Each Record opt-out step by its Step id, summed over every version that had it: the Enrollmentswhose Contact it opted out, or found opted out already, and those it skipped, by reason,counted in the current period on the moment the Enrollment left the Step (ADR 0277). In Step idorder: one entry per Record opt-out step any Enrollment left in the period.
     * @param array<AutomationOptOutFigures>|null $value Value to set for the optOutSteps property.
    */
    public function setOptOutSteps(?array $value): void {
        $this->getBackingStore()->set('optOutSteps', $value);
    }

    /**
     * Sets the paths property value. Each path of a Branch (its unknown path included), of a Split and of a Wait for event by itsfork's Step id and its own id: the enrollments that took it and how many of them reached thegoal, over the automation's whole history, each summed over every version that had the path.Sorted by the newest of those versions, then by the fork's place there and the path's place inthe fork: one entry per path an enrollment took, so a path none took has none
     * @param array<AutomationPathFigures>|null $value Value to set for the paths property.
    */
    public function setPaths(?array $value): void {
        $this->getBackingStore()->set('paths', $value);
    }

    /**
     * Sets the results property value. What the automation's enrollments did over the chosen period and the period before it
     * @param AutomationResults|null $value Value to set for the results property.
    */
    public function setResults(?AutomationResults $value): void {
        $this->getBackingStore()->set('results', $value);
    }

    /**
     * Sets the revenue property value. Orders credited to the automation and their net revenue, over its whole history (ADR 0064)
     * @param MessageRevenue|null $value Value to set for the revenue property.
    */
    public function setRevenue(?MessageRevenue $value): void {
        $this->getBackingStore()->set('revenue', $value);
    }

    /**
     * Sets the revenuePerRecipient property value. The automation's attributed revenue over its tracked messages on every channel, over its whole history (ADR 0191); untracked messages excluded, not revenue per Contact
     * @param RevenuePerRecipient|null $value Value to set for the revenuePerRecipient property.
    */
    public function setRevenuePerRecipient(?RevenuePerRecipient $value): void {
        $this->getBackingStore()->set('revenuePerRecipient', $value);
    }

    /**
     * Sets the setFieldSteps property value. Each Set field step by its Step id, summed over every version that had it: the Enrollments itwrote for and those it skipped, by reason, counted in the current period on the moment theEnrollment left the Step (ADR 0125). In Step id order: one entry per Set field step anyEnrollment left in the period.
     * @param array<AutomationSetFieldFigures>|null $value Value to set for the setFieldSteps property.
    */
    public function setSetFieldSteps(?array $value): void {
        $this->getBackingStore()->set('setFieldSteps', $value);
    }

    /**
     * Sets the splits property value. Each Split of the version read (the `version` query, the live one by default): its paths'figures over that version's enrollments and each path other than the first, the control,against the control (ADR 0192). Publishing a new version starts the comparison again, so anearlier version is read by its number. Empty for a version with no Split
     * @param array<AutomationSplitFigures>|null $value Value to set for the splits property.
    */
    public function setSplits(?array $value): void {
        $this->getBackingStore()->set('splits', $value);
    }

    /**
     * Sets the steps property value. The send Steps' messages by Step id, each summed over every version that had the Step andsorted by the newest of those versions, then by its place there: one entry per Step any of theautomation's messages was sent from or an active enrollment's send waits at now
     * @param array<AutomationStepFigures>|null $value Value to set for the steps property.
    */
    public function setSteps(?array $value): void {
        $this->getBackingStore()->set('steps', $value);
    }

    /**
     * Sets the unsubscribed property value. The unsubscribes recorded through the automation on each Channel, over its whole history: its`<channel>.unsubscribed` Events. An Erasure clears the automation from an erased Contact'sEvents, so their unsubscribes no longer count here
     * @param AutomationUnsubscribed|null $value Value to set for the unsubscribed property.
    */
    public function setUnsubscribed(?AutomationUnsubscribed $value): void {
        $this->getBackingStore()->set('unsubscribed', $value);
    }

    /**
     * Sets the versionSteps property value. The send Steps' messages by version and Step id, in version order and, within a version, inits Step order
     * @param array<AutomationVersionStepFigures>|null $value Value to set for the versionSteps property.
    */
    public function setVersionSteps(?array $value): void {
        $this->getBackingStore()->set('versionSteps', $value);
    }

    /**
     * Sets the waitUntilSteps property value. Each Wait until by its Step id, summed over every version that had it: the enrollments thatleft it in the current period without waiting, because its date had no moment ahead within 366days (ADR 0126). In Step id order: one entry per Wait until any enrollment left so, so one thatevery enrollment waited on has none
     * @param array<AutomationWaitUntilFigures>|null $value Value to set for the waitUntilSteps property.
    */
    public function setWaitUntilSteps(?array $value): void {
        $this->getBackingStore()->set('waitUntilSteps', $value);
    }

}
