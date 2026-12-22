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
 * Composed type wrapper for classes EmailComplainedWebhookEvent_subjectMember1, string
*/
class EmailComplainedWebhookEvent_subject implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EmailComplainedWebhookEvent_subject and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EmailComplainedWebhookEvent_subject
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EmailComplainedWebhookEvent_subject {
        $result = new EmailComplainedWebhookEvent_subject();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setEmailComplainedWebhookEventSubjectMember1(new EmailComplainedWebhookEvent_subjectMember1());
        }
        return $result;
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the EmailComplainedWebhookEvent_subjectMember1 property value. Composed type representation for type EmailComplainedWebhookEvent_subjectMember1
     * @return EmailComplainedWebhookEvent_subjectMember1|null
    */
    public function getEmailComplainedWebhookEventSubjectMember1(): ?EmailComplainedWebhookEvent_subjectMember1 {
        $val = $this->getBackingStore()->get('emailComplainedWebhookEvent_subjectMember1');
        if (is_null($val) || $val instanceof EmailComplainedWebhookEvent_subjectMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'emailComplainedWebhookEvent_subjectMember1'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getEmailComplainedWebhookEventSubjectMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getEmailComplainedWebhookEventSubjectMember1());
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
            $writer->writeObjectValue(null, $this->getEmailComplainedWebhookEventSubjectMember1());
        }
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the EmailComplainedWebhookEvent_subjectMember1 property value. Composed type representation for type EmailComplainedWebhookEvent_subjectMember1
     * @param EmailComplainedWebhookEvent_subjectMember1|null $value Value to set for the EmailComplainedWebhookEvent_subjectMember1 property.
    */
    public function setEmailComplainedWebhookEventSubjectMember1(?EmailComplainedWebhookEvent_subjectMember1 $value): void {
        $this->getBackingStore()->set('emailComplainedWebhookEvent_subjectMember1', $value);
    }

    /**
     * Sets the string property value. Composed type representation for type string
     * @param string|null $value Value to set for the string property.
    */
    public function setString(?string $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
