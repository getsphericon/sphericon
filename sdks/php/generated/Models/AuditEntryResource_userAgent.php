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
 * Composed type wrapper for classes AuditEntryResource_userAgentMember1, string
*/
class AuditEntryResource_userAgent implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AuditEntryResource_userAgent and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AuditEntryResource_userAgent
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AuditEntryResource_userAgent {
        $result = new AuditEntryResource_userAgent();
        if ($parseNode->getStringValue() !== null) {
            $result->setString($parseNode->getStringValue());
        } else {
            $result->setAuditEntryResourceUserAgentMember1(new AuditEntryResource_userAgentMember1());
        }
        return $result;
    }

    /**
     * Gets the AuditEntryResource_userAgentMember1 property value. Composed type representation for type AuditEntryResource_userAgentMember1
     * @return AuditEntryResource_userAgentMember1|null
    */
    public function getAuditEntryResourceUserAgentMember1(): ?AuditEntryResource_userAgentMember1 {
        $val = $this->getBackingStore()->get('auditEntryResource_userAgentMember1');
        if (is_null($val) || $val instanceof AuditEntryResource_userAgentMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'auditEntryResource_userAgentMember1'");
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
        if ($this->getAuditEntryResourceUserAgentMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getAuditEntryResourceUserAgentMember1());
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
            $writer->writeObjectValue(null, $this->getAuditEntryResourceUserAgentMember1());
        }
    }

    /**
     * Sets the AuditEntryResource_userAgentMember1 property value. Composed type representation for type AuditEntryResource_userAgentMember1
     * @param AuditEntryResource_userAgentMember1|null $value Value to set for the AuditEntryResource_userAgentMember1 property.
    */
    public function setAuditEntryResourceUserAgentMember1(?AuditEntryResource_userAgentMember1 $value): void {
        $this->getBackingStore()->set('auditEntryResource_userAgentMember1', $value);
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
