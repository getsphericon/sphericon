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
 * An Event matcher that exits an Automation Enrollment.
*/
class AutomationExitMatcher implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationExitMatcher and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationExitMatcher
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationExitMatcher {
        return new AutomationExitMatcher();
    }

    /**
     * Gets the action property value. The Event action (e.g. "plan_downgraded", "contact.tagged"). Any customer action; of theemail events only opened, clicked and unsubscribed.
     * @return string|null
    */
    public function getAction(): ?string {
        $val = $this->getBackingStore()->get('action');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'action'");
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
     * Gets the coversAutomationEmail property value. For `email.unsubscribed`, require the source actually opted out of to be this Automation,its Topic, or all marketing email. The message that prompted the opt-out does not determinewhich source the Contact left. Omitted or false matches by action and filter alone.
     * @return bool|null
    */
    public function getCoversAutomationEmail(): ?bool {
        $val = $this->getBackingStore()->get('coversAutomationEmail');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'coversAutomationEmail'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'action' => fn(ParseNode $n) => $o->setAction($n->getStringValue()),
            'coversAutomationEmail' => fn(ParseNode $n) => $o->setCoversAutomationEmail($n->getBooleanValue()),
            'filter' => fn(ParseNode $n) => $o->setFilter($n->getObjectValue([EventFilter::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the filter property value. The tests of the Event's own properties it must pass; absent, every Event of the actionmatches. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message's sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
     * @return EventFilter|null
    */
    public function getFilter(): ?EventFilter {
        $val = $this->getBackingStore()->get('filter');
        if (is_null($val) || $val instanceof EventFilter) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'filter'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('action', $this->getAction());
        $writer->writeBooleanValue('coversAutomationEmail', $this->getCoversAutomationEmail());
        $writer->writeObjectValue('filter', $this->getFilter());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the action property value. The Event action (e.g. "plan_downgraded", "contact.tagged"). Any customer action; of theemail events only opened, clicked and unsubscribed.
     * @param string|null $value Value to set for the action property.
    */
    public function setAction(?string $value): void {
        $this->getBackingStore()->set('action', $value);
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
     * Sets the coversAutomationEmail property value. For `email.unsubscribed`, require the source actually opted out of to be this Automation,its Topic, or all marketing email. The message that prompted the opt-out does not determinewhich source the Contact left. Omitted or false matches by action and filter alone.
     * @param bool|null $value Value to set for the coversAutomationEmail property.
    */
    public function setCoversAutomationEmail(?bool $value): void {
        $this->getBackingStore()->set('coversAutomationEmail', $value);
    }

    /**
     * Sets the filter property value. The tests of the Event's own properties it must pass; absent, every Event of the actionmatches. The `tag` of contact.tagged and contact.untagged and the `key` ofcontact.field_changed, tested by eq or neq, must name a Tag or Custom field of the Workspace. Ona message's sent, delivery and engagement Events it may name the Broadcast or Automation thatsent the message (`sentBy`).
     * @param EventFilter|null $value Value to set for the filter property.
    */
    public function setFilter(?EventFilter $value): void {
        $this->getBackingStore()->set('filter', $value);
    }

}
