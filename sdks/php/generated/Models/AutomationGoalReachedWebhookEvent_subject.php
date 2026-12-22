<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\ParseNodeHelper;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes AutomationGoalReachedWebhookEvent_subjectMember1, string
*/
class AutomationGoalReachedWebhookEvent_subject implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationGoalReachedWebhookEvent_subject and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationGoalReachedWebhookEvent_subject
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationGoalReachedWebhookEvent_subject {
        $result = new AutomationGoalReachedWebhookEvent_subject();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setAutomationGoalReachedWebhookEventSubjectMember1(new AutomationGoalReachedWebhookEvent_subjectMember1());
        }
        return $result;
    }

    /**
     * Gets the AutomationGoalReachedWebhookEvent_subjectMember1 property value. Composed type representation for type AutomationGoalReachedWebhookEvent_subjectMember1
     * @return AutomationGoalReachedWebhookEvent_subjectMember1|null
    */
    public function getAutomationGoalReachedWebhookEventSubjectMember1(): ?AutomationGoalReachedWebhookEvent_subjectMember1 {
        $val = $this->getBackingStore()->get('automationGoalReachedWebhookEvent_subjectMember1');
        if (is_null($val) || $val instanceof AutomationGoalReachedWebhookEvent_subjectMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationGoalReachedWebhookEvent_subjectMember1'");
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
        if ($this->getAutomationGoalReachedWebhookEventSubjectMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getAutomationGoalReachedWebhookEventSubjectMember1());
        }
        return [];
    }

    /**
     * Gets the string property value. Composed type representation for type string
     * @return string|null
    */
    public function getString(): ?string {
        $val = $this->getBackingStore()->get('string');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'string'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getString() !== null) {
            $writer->writeStringValue(null, $this->getString());
        } else {
            $writer->writeObjectValue(null, $this->getAutomationGoalReachedWebhookEventSubjectMember1());
        }
    }

    /**
     * Sets the AutomationGoalReachedWebhookEvent_subjectMember1 property value. Composed type representation for type AutomationGoalReachedWebhookEvent_subjectMember1
     * @param AutomationGoalReachedWebhookEvent_subjectMember1|null $value Value to set for the AutomationGoalReachedWebhookEvent_subjectMember1 property.
    */
    public function setAutomationGoalReachedWebhookEventSubjectMember1(?AutomationGoalReachedWebhookEvent_subjectMember1 $value): void {
        $this->getBackingStore()->set('automationGoalReachedWebhookEvent_subjectMember1', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
