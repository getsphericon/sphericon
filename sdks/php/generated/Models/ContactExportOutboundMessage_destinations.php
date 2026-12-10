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
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Composed type wrapper for classes array, ContactExportOutboundMessage_destinationsMember1
*/
class ContactExportOutboundMessage_destinations implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactExportOutboundMessage_destinations and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactExportOutboundMessage_destinations
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactExportOutboundMessage_destinations {
        $result = new ContactExportOutboundMessage_destinations();
        if ($parseNode->getCollectionOfPrimitiveValues('string') !== null) {
            $result->setString($parseNode->getCollectionOfPrimitiveValues('string'));
        } else {
            $result->setContactExportOutboundMessageDestinationsMember1(new ContactExportOutboundMessage_destinationsMember1());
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
     * Gets the ContactExportOutboundMessage_destinationsMember1 property value. Composed type representation for type ContactExportOutboundMessage_destinationsMember1
     * @return ContactExportOutboundMessage_destinationsMember1|null
    */
    public function getContactExportOutboundMessageDestinationsMember1(): ?ContactExportOutboundMessage_destinationsMember1 {
        $val = $this->getBackingStore()->get('contactExportOutboundMessage_destinationsMember1');
        if (is_null($val) || $val instanceof ContactExportOutboundMessage_destinationsMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactExportOutboundMessage_destinationsMember1'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getContactExportOutboundMessageDestinationsMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getContactExportOutboundMessageDestinationsMember1());
        }
        return [];
    }

    /**
     * Gets the string property value. Composed type representation for type array
     * @return array<string>|null
    */
    public function getString(): ?array {
        $val = $this->getBackingStore()->get('string');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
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
            $writer->writeCollectionOfPrimitiveValues(null, $this->getString());
        } else {
            $writer->writeObjectValue(null, $this->getContactExportOutboundMessageDestinationsMember1());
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
     * Sets the ContactExportOutboundMessage_destinationsMember1 property value. Composed type representation for type ContactExportOutboundMessage_destinationsMember1
     * @param ContactExportOutboundMessage_destinationsMember1|null $value Value to set for the ContactExportOutboundMessage_destinationsMember1 property.
    */
    public function setContactExportOutboundMessageDestinationsMember1(?ContactExportOutboundMessage_destinationsMember1 $value): void {
        $this->getBackingStore()->set('contactExportOutboundMessage_destinationsMember1', $value);
    }

    /**
     * Sets the string property value. Composed type representation for type array
     * @param array<string>|null $value Value to set for the string property.
    */
    public function setString(?array $value): void {
        $this->getBackingStore()->set('string', $value);
    }

}
