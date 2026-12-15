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
 * A Step that mails chosen Members of the Workspace a Notice about the Contact, from the System sender, in a fixed frame that names the Automation, the Contact and links to the Contact (ADR 0125). It is a Rule's Notify Action with the Step's id beside it. The Notice is queued with the Enrollment's move and delivered off it: an exit right after the Step cannot recall it and a failed delivery never fails the Enrollment. Over the Workspace's hourly cap, with no Member left or with no System sender, the Step is skipped with `notify_cap`, `no_members` or `no_system_sender`; where the text cannot be rendered with the Contact's data (it goes past what a render may do), with `render_failed`. The Enrollment goes on in every case.
*/
class NotifyStep implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new NotifyStep and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return NotifyStep
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): NotifyStep {
        return new NotifyStep();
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'membershipIds' => function (ParseNode $n) {
                $val = $n->getCollectionOfPrimitiveValues();
                if (is_array($val)) {
                    TypeUtils::validateCollectionValues($val, 'string');
                }
                /** @var array<string>|null $val */
                $this->setMembershipIds($val);
            },
            'text' => fn(ParseNode $n) => $o->setText($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(NotifyStep_type::class)),
        ];
    }

    /**
     * Gets the id property value. The Step's id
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
     * Gets the membershipIds property value. The Memberships to mail, one to ten, as saved: one of a Member who left is still listed
     * @return array<string>|null
    */
    public function getMembershipIds(): ?array {
        $val = $this->getBackingStore()->get('membershipIds');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, 'string');
            /** @var array<string>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'membershipIds'");
    }

    /**
     * Gets the text property value. The author's text, Liquid in plain text that names the Contact's fields and `event`
     * @return string|null
    */
    public function getText(): ?string {
        $val = $this->getBackingStore()->get('text');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'text'");
    }

    /**
     * Gets the type property value. The type property
     * @return NotifyStep_type|null
    */
    public function getType(): ?NotifyStep_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof NotifyStep_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('id', $this->getId());
        $writer->writeCollectionOfPrimitiveValues('membershipIds', $this->getMembershipIds());
        $writer->writeStringValue('text', $this->getText());
        $writer->writeEnumValue('type', $this->getType());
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
     * Sets the id property value. The Step's id
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the membershipIds property value. The Memberships to mail, one to ten, as saved: one of a Member who left is still listed
     * @param array<string>|null $value Value to set for the membershipIds property.
    */
    public function setMembershipIds(?array $value): void {
        $this->getBackingStore()->set('membershipIds', $value);
    }

    /**
     * Sets the text property value. The author's text, Liquid in plain text that names the Contact's fields and `event`
     * @param string|null $value Value to set for the text property.
    */
    public function setText(?string $value): void {
        $this->getBackingStore()->set('text', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param NotifyStep_type|null $value Value to set for the type property.
    */
    public function setType(?NotifyStep_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}
